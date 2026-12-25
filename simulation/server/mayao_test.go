package main

import (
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
}

func newVirtualDevice(t *testing.T, f *Fleet, name string) *virtualDevice {
	t.Helper()
	if testing.Short() {
		t.Skip("bỏ qua máy ảo khi chạy -short")
	}
	buildOnce.Do(func() { buildError = exec.Command("../may-ao/bien-dich.sh").Run() })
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
	d := &virtualDevice{t: t, fleet: f, id: id, setup: newSetup(id, key), flash: t.TempDir()}
	d.powerOn()
	t.Cleanup(d.powerOff)
	return d
}

func (d *virtualDevice) powerOn() {
	d.t.Helper()
	d.process = exec.Command("../may-ao/build/may-ao")
	d.process.Env = append(os.Environ(), "NVS="+d.flash, "SETUP="+d.setup, "TOC_DO=5")
	log, _ := os.OpenFile(filepath.Join(d.flash, "nhat-ky.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	d.process.Stdout = log
	read, write, _ := os.Pipe()
	d.process.Stdin, d.stdin = read, write
	if err := d.process.Start(); err != nil {
		d.t.Fatal(err)
	}
	read.Close()
	log.Close()
	d.waitFor("nối vào broker", func() bool { return d.fleet.broker.connected(d.id) })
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
		list, _ := d.fleet.store.batches(d.id)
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
	for i, d := range devices {
		d.waitLog("BẬT: bơm") // cả ba đang bơm trước khi máy nào xong
		got := d.batch("w-" + d.id)
		if got.State != "DONE" {
			t.Errorf("%s: %+v", d.id, got)
		}
		for k := range 3 {
			if want := ratios[i][k] * totals[i] / 100; !near(got.Gram[k], want, 1) {
				t.Errorf("%s màu %d: cần %.1f g, được %.1f g", d.id, k, want, got.Gram[k])
			}
		}
		if list, _ := f.store.batches(d.id); len(list) != 1 {
			t.Errorf("%s có %d mẻ, cần 1", d.id, len(list))
		}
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
	d.waitLog("Từ chối lệnh pha: Co me 30-300 g")
	d.mix("qua-nho", 100, 0, 0, 5)
	d.mix("ti-le-sai", 90, 90, 90, 100)
	d.waitLog("Từ chối lệnh pha: Cong thuc sai")
	d.mix("am", 150, -50, 0, 100)
	d.mix("dung", 100, 0, 0, 30)
	if got := d.batch("dung"); got.State != "DONE" {
		t.Errorf("lệnh đúng sau các lệnh sai: %+v", got)
	}
	if list, _ := d.fleet.store.batches(d.id); len(list) != 1 {
		t.Errorf("có %d mẻ, cần 1", len(list))
	}
	if count := strings.Count(d.log(), "Từ chối"); count != 4 {
		t.Errorf("từ chối %d lần, cần 4:\n%s", count, d.log())
	}
}

// Bấm nút trên máy cùng lúc với lệnh từ web, và gửi trùng lệnh: vẫn chỉ một mẻ được pha.
func TestNutVaLenhWebCungLuc(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.waitLog("khay trống")
	d.do("nut 14")
	for range 3 {
		d.mix("w-1", 100, 0, 0, 30)
	}
	d.waitLog("Server đã lưu mẻ")
	time.Sleep(time.Second)
	if list, _ := d.fleet.store.batches(d.id); len(list) != 1 {
		t.Errorf("có %d mẻ, cần 1", len(list))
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

// Đứt dây cảm biến mức: trước đây máy hiểu là chai đầy.
func TestDutDayCamBien(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.waitLog("khay trống")
	d.do("vang 0")
	time.Sleep(2 * time.Second) // bằng 10 giây của máy, đủ đo ba lượt
	d.mix("co-vang", 0, 30, 70, 30)
	if got := d.batch("co-vang"); got.State != "ERROR" || got.Error != "Loi cam bien Y" || got.Gram != [3]float64{} {
		t.Errorf("phải báo lỗi cảm biến và chưa bơm gì: %+v", got)
	}
	d.mix("khong-vang", 60, 40, 0, 30) // mẻ không dùng ngăn đó thì vẫn pha được
	if got := d.batch("khong-vang"); got.State != "DONE" {
		t.Errorf("mẻ không dùng vàng: %+v", got)
	}
}

// Mạng treo giữa mẻ (gửi không được mà cũng không báo lỗi): máy vẫn pha xong và tắt đúng lúc.
// Trước đây task mạng giữ khóa nhật ký trong lúc gửi, nên controlTask bị kẹt theo.
func TestMangTreoVanPhaXong(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.mix("w-1", 0, 100, 0, 30)
	d.waitLog("GPIO27 BẬT")
	d.do("treo 1")
	d.waitLog("Tắt hết động cơ. w-1 DONE")
	d.do("treo 0")
	if got := d.batch("w-1"); got.State != "DONE" {
		t.Errorf("sau khi hết treo: %+v", got)
	}
}
