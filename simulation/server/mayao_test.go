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
