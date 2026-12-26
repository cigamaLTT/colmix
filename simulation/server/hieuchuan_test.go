package main

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
	"time"
)

// deviceConfig là hệ số một máy báo lên.
type deviceConfig struct {
	Ready                             bool
	Simulated                         bool
	ScaleZero, ScalePerGram, TrayGram float64
	StirSeconds                       int
	GramPerPercent, StopEarly         [3]float64
}

func (d *virtualDevice) config() (c deviceConfig) {
	d.fleet.hub.mu.Lock()
	defer d.fleet.hub.mu.Unlock()
	if raw, ok := d.fleet.hub.last[d.id]["config"].Data.(json.RawMessage); ok {
		json.Unmarshal(raw, &c)
	}
	return c
}

func (d *virtualDevice) calibrate(step string, color int, gram float64) {
	d.t.Helper()
	if err := d.fleet.send(d.id, CalibrateCommand{CommandID: "c-" + step, Action: "calibrate", Step: step, Color: color, Gram: gram}); err != nil {
		d.t.Fatal(err)
	}
}

// Cân lệch gốc hẳn đi, rồi làm đúng ba bước như trên web: phải cân đúng trở lại và pha đúng.
func TestHieuChuanCan(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.waitLog("khay trống")
	d.do("khay 1")
	d.do("lech -900000") // số âm, HX711 thật cũng có thể ra số âm
	time.Sleep(500 * time.Millisecond)

	d.calibrate("weight", 0, 500) // chưa đặt quả cân: không được nhận số đo này
	d.waitLog("Hiệu chuẩn weight")
	// Gốc cũ vẫn là 0 nên máy tưởng có vật nặng. Bước đầu phải là lấy gốc
	d.calibrate("zero", 0, 0)
	d.waitLog("Hiệu chuẩn zero: gốc -900000")
	d.calibrate("weight", 0, 500)
	d.waitLog("Từ chối lệnh: Can khong doi so")
	d.do("can 500")
	time.Sleep(500 * time.Millisecond)
	d.calibrate("weight", 0, 500)
	d.waitFor("hệ số mỗi gam", func() bool { return math.Abs(d.config().ScalePerGram-1000) < 1 })
	d.do("can 0")
	time.Sleep(500 * time.Millisecond)
	d.calibrate("tray", 0, 0) // chưa đặt khay
	d.waitLog("Từ chối lệnh: Khay qua nhe")

	d.powerOff() // hệ số nằm trong flash, mất điện vẫn còn
	d.powerOn()
	d.do("lech -900000")
	time.Sleep(500 * time.Millisecond)
	d.calibrate("tray", 0, 0)
	d.waitFor("khối lượng khay", func() bool { return math.Abs(d.config().TrayGram-300) < 0.5 })

	// Bơm giả lập ra tới 2 g mỗi nhịp. Cân mà chỉnh sai thì lệch hàng chục gam, nên ngưỡng này vẫn bắt được
	d.mix("w-1", 0, 100, 0, 60)
	if got := d.batch("w-1"); got.State != "DONE" || !near(got.Gram[1], 60, 2) {
		t.Errorf("sau khi hiệu chuẩn: %+v", got)
	}
}

// Bơm chảy mạnh khác thường: chỉ một lần bơm thử là số tắt sớm đã đúng, trong khoảng một nhịp bơm (3 g với bơm giả lập mạnh gấp 1,6).
func TestHieuChuanBom(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.do("bom 1.6")
	d.waitLog("khay trống")
	before := d.config().StopEarly[2]
	d.calibrate("pump", 2, 0)
	got := d.batch("c-pump")
	if got.State != "DONE" || got.Label != "Chinh bom Y" || got.Target != [3]float64{0, 0, 30} {
		t.Errorf("mẻ thử bơm: %+v", got)
	}
	d.waitFor("số tắt sớm mới", func() bool { return d.config().StopEarly[2] > before+0.3 })
	d.do("khay 0")
	time.Sleep(300 * time.Millisecond)
	d.mix("w-1", 0, 0, 100, 60)
	if got := d.batch("w-1"); !near(got.Gram[2], 60, 3.5) {
		t.Errorf("mẻ sau khi chỉnh bơm: %.2f g", got.Gram[2])
	}
	d.calibrate("bottle", 1, 500)
	d.waitFor("sức chứa chai", func() bool { return d.config().GramPerPercent[1] == 5 })
}

func TestHieuChuanQuaWeb(t *testing.T) {
	s := testSite(t)
	d := newFakeDevice(t, s.fleet, "A")
	admin, lan := s.user("sep", "admin"), s.user("lan", "operator", d.id)
	path := "/api/devices/" + d.id + "/calibrate"
	lan.want(403, "POST", path, `{"step":"zero"}`) // người pha không được đổi hệ số
	admin.want(400, "POST", path, `{"step":"weight","gram":5}`)
	admin.want(400, "POST", path, `{"step":"xoa-het"}`)
	admin.want(400, "POST", path, `{"step":"pump","color":3}`)
	admin.want(400, "POST", path, `{"step":"stir","seconds":-1}`)
	admin.want(200, "POST", path, `{"step":"weight","gram":500}`)
	var got CalibrateCommand
	json.Unmarshal([]byte(d.next()), &got)
	if got.Action != "calibrate" || got.Step != "weight" || got.Gram != 500 {
		t.Errorf("máy nhận %+v", got)
	}
}

// Quay thử động cơ lúc vừa ráp: không có khay vẫn chạy được, tự tắt đúng giờ, dừng được, và không vào lịch sử.
func TestThuDongCo(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.waitLog("khay trống")
	state := func() string {
		var s struct{ State string }
		d.fleet.hub.latest(d.id, "telemetry", &s)
		return s.State
	}
	trayGram := func() float64 {
		var s struct{ TrayGram float64 }
		d.fleet.hub.latest(d.id, "telemetry", &s)
		return s.TrayGram
	}
	test := func(motor int, seconds float64) {
		d.fleet.send(d.id, MotorCommand{"m", "motor", motor, seconds})
	}
	test(3, 3)
	d.waitFor("đang thử", func() bool { return state() == "TEST" })
	test(1, 3) // đang quay thì không nhận thêm
	d.waitLog("Từ chối lệnh: Dang pha me khac")
	d.waitFor("tự tắt", func() bool { return state() == "IDLE" })
	d.waitFor("bơm có chạy thật", func() bool { return trayGram() > 15 })
	d.pumpsOff()

	d.do("khay 1") // nhấc khay ra vẫn thử được
	d.waitLog("chưa có khay")
	test(4, 10)
	d.waitLog("Thử động cơ: khuấy")
	start := time.Now()
	d.fleet.send(d.id, map[string]string{"action": "stop"})
	d.waitFor("dừng", func() bool { return strings.Count(d.log(), "Tắt động cơ thử") == 2 })
	if time.Since(start) > time.Second {
		t.Error("bấm Dừng mà động cơ vẫn quay")
	}

	d.do("driver 1")
	test(1, 5)
	d.waitFor("báo quá tải", func() bool { return state() == "ERROR" })
	d.do("driver 0")
	time.Sleep(200 * time.Millisecond)
	test(2, 3) // hết quá tải thì phải chạy lại được, không cần khởi động lại máy
	d.waitFor("chạy lại sau quá tải", func() bool { return state() == "TEST" })
	d.waitFor("chạy đủ giờ", func() bool { return state() == "IDLE" })

	d.do("driver 1") // dòng vọt lên lúc vừa khởi động rồi hết: không phải quá tải
	time.Sleep(100 * time.Millisecond)
	test(3, 5)
	d.waitLog("Thử động cơ: vàng, 5 giây")
	time.Sleep(80 * time.Millisecond) // bằng 0,4 giây của máy
	d.do("driver 0")
	time.Sleep(400 * time.Millisecond)
	if state() != "TEST" {
		t.Errorf("dòng khởi động làm máy dừng: %s", state())
	}
	d.waitFor("chạy hết giờ", func() bool { return state() == "IDLE" })
	for _, bad := range []MotorCommand{{"x", "motor", 5, 3}, {"x", "motor", 0, 3}, {"x", "motor", 1, 60}} {
		d.fleet.send(d.id, bad)
	}
	d.waitFor("từ chối lệnh lạ", func() bool { return strings.Count(d.log(), "Từ chối lệnh: Lenh la") == 3 })
	if list, _ := d.fleet.store.deviceBatches(d.id); len(list) != 0 {
		t.Errorf("thử động cơ mà có %d mẻ trong lịch sử", len(list))
	}
}

func TestThuDongCoQuaWeb(t *testing.T) {
	s := testSite(t)
	d := newFakeDevice(t, s.fleet, "A")
	admin, lan := s.user("sep", "admin"), s.user("lan", "operator", d.id)
	path := "/api/devices/" + d.id + "/motor"
	lan.want(403, "POST", path, `{"motor":1,"seconds":3}`)
	admin.want(400, "POST", path, `{"motor":5,"seconds":3}`)
	admin.want(400, "POST", path, `{"motor":1,"seconds":60}`)
	admin.want(200, "POST", path, `{"motor":4,"seconds":3}`)
	var got MotorCommand
	json.Unmarshal([]byte(d.next()), &got)
	if got.Action != "motor" || got.Motor != 4 || got.Seconds != 3 {
		t.Errorf("máy nhận %+v", got)
	}
}

// Khay nhẹ 56 g như khay thật của nhóm: hiệu chuẩn, pha, và nhận ra lúc bị nhấc đi đều phải đúng.
func TestKhayNhe(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.powerOff()
	eventually(t, "máy rời đi", func() bool { return !d.fleet.broker.connected(d.id) })
	d.powerOn("KHAY=55.8")
	d.waitFor("nối lại", func() bool { return strings.Count(d.log(), "MQTT đã nối") == 2 })
	time.Sleep(300 * time.Millisecond)
	d.calibrate("tray", 0, 0)
	d.waitFor("khối lượng khay", func() bool { return near(d.config().TrayGram, 55.8, 0.2) })
	d.waitLog("khay trống")
	d.mixRaw("w-1", 0, 100, 0, 30)
	if got := d.batch("w-1"); got.State != "DONE" || !near(got.Gram[1], 30, 2.5) {
		t.Errorf("pha với khay nhẹ: %+v", got)
	}
	d.do("khay 0")
	time.Sleep(300 * time.Millisecond)
	d.mixRaw("w-2", 0, 100, 0, 200)
	d.waitFor("đang bơm", func() bool { return strings.Count(d.log(), "GPIO32 BẬT") == 2 })
	d.do("khay 1")
	if got := d.batch("w-2"); got.State != "ERROR" || got.Error != "Khay bi nhac ra" {
		t.Errorf("nhấc khay nhẹ: %+v", got)
	}
}

// Thời gian khuấy: mặc định 45 giây, đổi trên web, còn nguyên sau khi mất điện, và 0 là không khuấy.
func TestThoiGianKhuay(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.powerOff()
	eventually(t, "máy rời đi", func() bool { return !d.fleet.broker.connected(d.id) })
	os.Remove(d.flash + "/setup.stir")
	d.freshStir = true
	d.powerOn()
	d.waitFor("mặc định 45 giây", func() bool { return d.config().StirSeconds == 45 })
	set := func(seconds int) {
		d.fleet.send(d.id, CalibrateCommand{CommandID: "k", Action: "calibrate", Step: "stir", Seconds: seconds})
	}
	set(5000)
	d.waitLog("Từ chối lệnh: So giay sai")
	set(20)
	d.waitFor("đã đổi", func() bool { return d.config().StirSeconds == 20 })
	tray := d.config().TrayGram
	d.powerOff()
	eventually(t, "máy rời đi", func() bool { return !d.fleet.broker.connected(d.id) })
	d.powerOn()
	d.waitFor("còn nguyên sau khi mất điện", func() bool {
		return strings.Count(d.log(), "MQTT đã nối") == 3 && d.config().StirSeconds == 20 && d.config().TrayGram == tray
	})
	d.mix("w-1", 100, 0, 0, 30)
	d.waitLog("khuấy 20 giây")
	set(0) // đổi giữa lúc khuấy thì lần sau mới tính
	if got := d.batch("w-1"); got.State != "DONE" {
		t.Errorf("mẻ có khuấy: %+v", got)
	}
	d.mixRaw("w-2", 100, 0, 0, 30)
	if got := d.batch("w-2"); got.State != "DONE" || strings.Count(d.log(), "BẬT: khuấy") != 1 {
		t.Errorf("để 0 giây mà vẫn khuấy: %+v", got)
	}
}
