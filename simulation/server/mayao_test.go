package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Các test trong file này chạy firmware thật (sketch.ino biên dịch cho Linux), không phải máy giả.
// Đồng hồ của máy ảo chạy nhanh gấp 5 để đỡ phải chờ.

var buildOnce sync.Once
var buildError error

// virtualDevice là một ESP32 ảo, chạy trong một tiến trình riêng.
type virtualDevice struct {
	t       *testing.T
	fleet   *Fleet
	id      string
	setup   string
	flash   string // thư mục giữ flash, còn nguyên khi tắt máy
	process *exec.Cmd
	stdin   *os.File

	freshStir bool // giữ thời gian khuấy mặc định của firmware
}

func newVirtualDevice(t *testing.T, f *Fleet, name string) *virtualDevice {
	t.Helper()
	if testing.Short() {
		t.Skip("bỏ qua máy ảo khi chạy -short")
	}
	buildOnce.Do(func() { buildError = exec.Command("make", "-C", "..", "may-ao").Run() })
	if buildError != nil {
		t.Fatal("không biên dịch được máy ảo: ", buildError)
	}
	id, key, err := f.add(name)
	if err != nil {
		t.Fatal(err)
	}
	host, port, _ := strings.Cut(f.broker.address, ":")
	t.Setenv("MQTT_HOST", host)
	t.Setenv("MQTT_PORT", port)
	setup, err := f.store.setupCode(id, key)
	if err != nil {
		t.Fatal(err)
	}
	d := &virtualDevice{t: t, fleet: f, id: id, setup: setup, flash: t.TempDir()}
	d.powerOn()
	t.Cleanup(d.powerOff)
	return d
}

func (d *virtualDevice) powerOn(env ...string) {
	d.t.Helper()
	d.process = exec.Command("../may-ao/build/may-ao")
	if _, err := os.Stat(d.flash + "/setup.stir"); err != nil && !d.freshStir {
		os.WriteFile(d.flash+"/setup.stir", []byte{15, 0, 0, 0}, 0o600) // mặc định 45 giây, test chờ lâu
	}
	d.process.Env = append(os.Environ(), "NVS="+d.flash, "TOC_DO=5")
	if d.setup != "" {
		d.process.Env = append(d.process.Env, "SETUP="+d.setup)
	}
	d.process.Env = append(d.process.Env, env...)
	log, _ := os.OpenFile(filepath.Join(d.flash, "nhat-ky.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	d.process.Stdout = log
	read, write, _ := os.Pipe()
	d.process.Stdin, d.stdin = read, write
	if err := d.process.Start(); err != nil {
		d.t.Fatal(err)
	}
	read.Close()
	log.Close()
	if len(env) == 0 {
		d.waitFor("nối vào broker", func() bool { return d.fleet.broker.connected(d.id) })
	}
}

// powerOff giết hẳn tiến trình: giống rút điện, chương trình không kịp làm gì.
func (d *virtualDevice) powerOff() {
	d.process.Process.Kill()
	d.process.Wait()
	d.stdin.Close()
}

// do gõ một lệnh vào máy ảo, ví dụ "nghet 1".
func (d *virtualDevice) do(command string) { d.stdin.WriteString(command + "\n") }

func (d *virtualDevice) log() string {
	text, _ := os.ReadFile(filepath.Join(d.flash, "nhat-ky.txt"))
	return string(text)
}

func (d *virtualDevice) waitFor(what string, ok func() bool) {
	d.t.Helper()
	for start := time.Now(); time.Since(start) < 30*time.Second; time.Sleep(20 * time.Millisecond) {
		if ok() {
			return
		}
	}
	d.t.Fatalf("%s: chờ mãi không thấy %s. Nhật ký:\n%s", d.id, what, d.log())
}

func (d *virtualDevice) waitLog(text string) {
	d.t.Helper()
	d.waitFor(`"`+text+`"`, func() bool { return strings.Contains(d.log(), text) })
}

func (d *virtualDevice) mix(id string, c, m, y, total float64) {
	d.t.Helper()
	d.waitLog("khay trống")
	d.mixRaw(id, c, m, y, total)
}

// mixRaw gửi lệnh pha ngay, không chờ khay trống.
func (d *virtualDevice) mixRaw(id string, c, m, y, total float64) {
	d.t.Helper()
	d.waitFor("sẵn sàng nhận lệnh", func() bool { return d.fleet.broker.connected(d.id) })
	err := d.fleet.send(d.id, MixCommand{Action: "mix", CommandID: id, Label: id, C: c, M: m, Y: y, TotalGram: total})
	if err != nil {
		d.t.Fatal(err)
	}
}

// batch chờ đến khi có kết quả của mẻ này trong database.
func (d *virtualDevice) batch(id string) (found Result) {
	d.t.Helper()
	d.waitFor("kết quả mẻ "+id, func() bool {
		list, _ := d.fleet.store.deviceBatches(d.id)
		for _, r := range list {
			if r.CommandID == id {
				found = r
				return true
			}
		}
		return false
	})
	return found
}

func near(a, b, tolerance float64) bool { return a-b < tolerance && b-a < tolerance }

func TestBaMayPhaCungLuc(t *testing.T) {
	f := testFleet(t)
	ratios := [][3]float64{{20, 0, 80}, {0, 100, 0}, {60, 40, 0}}
	totals := []float64{30, 60, 90}
	var devices []*virtualDevice
	for i := range ratios {
		devices = append(devices, newVirtualDevice(t, f, "Máy "+string(rune('A'+i))))
	}
	for i, d := range devices {
		d.mix("w-"+d.id, ratios[i][0], ratios[i][1], ratios[i][2], totals[i])
	}
	// Cả ba đã bật bơm mà chưa máy nào có kết quả, tức là đang pha cùng lúc
	for _, d := range devices {
		d.waitLog("BẬT: bơm")
	}
	for _, d := range devices {
		if list, _ := f.store.deviceBatches(d.id); len(list) != 0 {
			t.Fatalf("%s đã pha xong trước khi cả ba cùng bơm", d.id)
		}
	}
	for i, d := range devices {
		got := d.batch("w-" + d.id)
		if got.State != "DONE" {
			t.Errorf("%s: %+v", d.id, got)
		}
		for k := range 3 {
			if want := ratios[i][k] * totals[i] / 100; !near(got.Gram[k], want, 1) {
				t.Errorf("%s màu %d: cần %.1f g, được %.1f g", d.id, k, want, got.Gram[k])
			}
		}
		if list, _ := f.store.deviceBatches(d.id); len(list) != 1 {
			t.Errorf("%s có %d mẻ, cần 1", d.id, len(list))
		}
		t.Logf("%s: cần %v%% của %.0f g, mô phỏng bơm %.1f g", d.id, ratios[i], totals[i], got.Gram)
	}
}

func TestDungMayNayKhongDungMayKia(t *testing.T) {
	f := testFleet(t)
	a, b := newVirtualDevice(t, f, "A"), newVirtualDevice(t, f, "B")
	a.mix("w-a", 100, 0, 0, 60)
	b.mix("w-b", 100, 0, 0, 60)
	a.waitLog("GPIO25 BẬT")
	if err := f.send(a.id, map[string]string{"action": "stop"}); err != nil {
		t.Fatal(err)
	}
	if got := a.batch("w-a"); got.State != "STOPPED" {
		t.Errorf("máy A: %+v", got)
	}
	if got := b.batch("w-b"); got.State != "DONE" {
		t.Errorf("máy B: %+v", got)
	}
}

// Gửi thẳng lệnh sai xuống máy, bỏ qua kiểm tra của server.
func TestMayTuChanLenhSai(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.mix("qua-to", 34, 33, 33, 1500)
	d.waitLog("Từ chối lệnh: Co me 5-300 g")
	d.mix("qua-nho", 100, 0, 0, 3)
	d.mix("ti-le-sai", 90, 90, 90, 100)
	d.waitLog("Từ chối lệnh: Cong thuc sai")
	d.mix("am", 150, -50, 0, 100)
	d.mix("dung", 100, 0, 0, 30)
	if got := d.batch("dung"); got.State != "DONE" {
		t.Errorf("lệnh đúng sau các lệnh sai: %+v", got)
	}
	if list, _ := d.fleet.store.deviceBatches(d.id); len(list) != 1 {
		t.Errorf("có %d mẻ, cần 1", len(list))
	}
	if count := strings.Count(d.log(), "Từ chối"); count != 4 {
		t.Errorf("từ chối %d lần, cần 4:\n%s", count, d.log())
	}
}

// Nhiều lệnh tới dồn dập, có cả lệnh gửi trùng: chỉ một mẻ được pha.
func TestLenhDonDap(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.waitLog("khay trống")
	for _, id := range []string{"w-1", "w-1", "w-2", "w-1", "w-2"} {
		d.mixRaw(id, 100, 0, 0, 30)
	}
	d.waitLog("Server đã lưu mẻ")
	time.Sleep(time.Second)
	if list, _ := d.fleet.store.deviceBatches(d.id); len(list) != 1 || list[0].CommandID != "w-1" {
		t.Errorf("cần đúng một mẻ w-1: %+v", list)
	}
	if count := strings.Count(d.log(), "Nhận lệnh pha"); count != 1 {
		t.Errorf("pha %d lần, cần 1", count)
	}
}

// Dừng ngay sau lệnh pha: trước đây controlTask xóa cờ dừng khi bắt đầu mẻ nên lệnh Dừng bị mất.
func TestDungNgaySauLenhPha(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.mix("w-1", 100, 0, 0, 100)
	d.fleet.send(d.id, map[string]string{"action": "stop"})
	if got := d.batch("w-1"); got.State != "STOPPED" || got.Gram[0] > 0.5 {
		t.Errorf("mẻ phải dừng trước khi bơm: %+v", got)
	}
}

// Đứt dây cảm biến mức: chỉ nhắc, vẫn pha đúng số gam vì cân mới là thứ quyết định.
func TestDutDayCamBien(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.waitLog("khay trống")
	d.do("vang 0")
	time.Sleep(2 * time.Second) // bằng 10 giây của máy, đủ đo ba lượt
	d.mix("w-1", 0, 30, 70, 30)
	if got := d.batch("w-1"); got.State != "DONE" || !near(got.Gram[2], 21, 1) {
		t.Errorf("cảm biến hỏng vẫn phải pha được: %+v", got)
	}
	d.waitLog("Nhắc: không đo được mức vàng")
	// Khay còn 30 g màu vẫn pha tiếp được, và số gam của mẻ mới không tính phần cũ
	d.mixRaw("w-2", 0, 100, 0, 5)
	if got := d.batch("w-2"); got.State != "DONE" || !near(got.Gram[1], 5, 1.5) {
		t.Errorf("pha tiếp vào khay còn màu: %+v", got)
	}
}

// Mạng treo giữa mẻ (gửi không được mà cũng không báo lỗi): máy vẫn pha xong và tắt đúng lúc.
// Trước đây task mạng giữ khóa nhật ký trong lúc gửi, nên controlTask bị kẹt theo.
func TestMangTreoVanPhaXong(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.mix("w-1", 0, 100, 0, 30)
	d.waitLog("GPIO32 BẬT")
	d.do("treo 1")
	d.waitLog("Tắt hết động cơ. w-1 DONE")
	d.do("treo 0")
	if got := d.batch("w-1"); got.State != "DONE" {
		t.Errorf("sau khi hết treo: %+v", got)
	}
}

// breakSaving làm server không lưu được mẻ, nên không xác nhận và máy phải giữ kết quả lại. Gọi hàm trả về để hết hỏng.
func (d *virtualDevice) breakSaving() (repair func()) {
	d.fleet.store.db.Exec(`CREATE TRIGGER hong BEFORE INSERT ON batches BEGIN SELECT RAISE(ABORT, 'hỏng đĩa'); END`)
	return func() { d.fleet.store.db.Exec(`DROP TRIGGER hong`) }
}

// Mất mạng giữa mẻ thì máy pha nốt. Rồi rút điện giữa mẻ sau: có lại đủ thứ thì đủ mọi mẻ.
func TestMatMangMatDienKhongMatKetQua(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	repair := d.breakSaving()
	for i, id := range []string{"w-1", "w-2"} {
		d.mix(id, 40, 30, 30, 60)
		d.waitFor("mẻ đang bơm", func() bool { return strings.Count(d.log(), "GPIO25 BẬT") == i+1 })
		d.do("wifi 0")
		d.waitFor("mẻ xong", func() bool { return strings.Count(d.log(), "Tắt hết động cơ") == i+1 })
		d.do("wifi 1")
		d.do("khay 0")
		time.Sleep(200 * time.Millisecond) // chờ cân thấy khay trống
	}
	d.mix("w-3", 40, 30, 30, 60)
	d.waitFor("mẻ thứ ba đang bơm", func() bool { return strings.Count(d.log(), "GPIO33 BẬT") == 3 })
	d.powerOff()
	repair()
	if list, _ := d.fleet.store.deviceBatches(d.id); len(list) != 0 {
		t.Fatalf("server hỏng mà vẫn có %d mẻ", len(list))
	}

	d.powerOn()
	var list []Result
	d.waitFor("đủ ba mẻ", func() bool { list, _ = d.fleet.store.deviceBatches(d.id); return len(list) == 3 })
	states := map[string]string{}
	for _, r := range list {
		states[r.CommandID] = r.State
	}
	if states["w-1"] != "DONE" || states["w-2"] != "DONE" || states["w-3"] != "POWER_LOSS" {
		t.Errorf("trạng thái các mẻ: %v", states)
	}
	d.waitFor("flash trống", func() bool { files, _ := filepath.Glob(d.flash + "/results.m*"); return len(files) == 0 })
	if strings.Count(d.log(), "BẬT: bơm") != 9 {
		t.Error("có điện lại mà máy tự bơm tiếp")
	}
}

// Bộ nhớ đầy 40 mẻ chưa gửi được thì không nhận mẻ mới. Server lưu được trở lại thì gửi đủ 40.
func TestDayBoNhoThiKhongPha(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	repair := d.breakSaving()
	d.mix("w-1", 100, 0, 0, 30)
	d.waitLog("Tắt hết động cơ")
	d.powerOff()

	// Nhân mẻ vừa pha ra đủ 40 ô, mỗi ô một số thứ tự và mã mẻ khác nhau
	one, err := os.ReadFile(d.flash + "/results.m0")
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < 40; i++ {
		binary.LittleEndian.PutUint32(one, uint32(i+1))
		copy(one[4:], fmt.Sprintf("w-%016d", i))
		os.WriteFile(fmt.Sprintf("%s/results.m%d", d.flash, i), one, 0o600)
	}
	d.powerOn()
	d.mix("w-2", 100, 0, 0, 30)
	d.waitLog("Từ chối lệnh: Day bo nho")

	repair()
	var count int
	d.waitFor("đủ 40 mẻ", func() bool {
		d.fleet.store.db.QueryRow(`SELECT count(*) FROM batches WHERE state = 'DONE'`).Scan(&count)
		return count == 40
	})
}

// Bơm chảy mạnh gấp 1,6 lần nên số tắt sớm ban đầu không còn đúng: mẻ đầu dư, máy tự chỉnh cho các mẻ sau.
func TestTuChinhTatSom(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.do("bom 1.6")
	var errors []float64
	for i := range 6 {
		id := fmt.Sprint("w-", i)
		d.mix(id, 100, 0, 0, 60)
		errors = append(errors, d.batch(id).Gram[0]-60)
		d.do("khay 0")
		time.Sleep(200 * time.Millisecond)
	}
	t.Logf("sai số từng mẻ trên mô phỏng (g): %.2f", errors)
	// Bơm chậm ở mức này ra 6 g/giây, cân 0,1 giây mới có một số, nên có học đúng thì vẫn lệch tới khoảng 0,6 g
	if errors[0] < 1 {
		t.Errorf("mẻ đầu phải dư rõ rệt thì test mới có nghĩa: %.2f", errors[0])
	}
	if last := (errors[3] + errors[4] + errors[5]) / 3; !near(last, 0, 0.8) {
		t.Errorf("ba mẻ cuối vẫn lệch trung bình %.2f g", last)
	}
	// Số đã học nằm trong flash, khởi động lại vẫn còn
	learned := d.config().StopEarly[0]
	d.powerOff()
	d.powerOn()
	d.waitFor("hệ số đã học", func() bool { return learned > 1.5 && near(d.config().StopEarly[0], learned, 0.001) })
}
