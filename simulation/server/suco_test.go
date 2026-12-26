package main

import (
	"strings"
	"testing"
	"time"
)

// Các sự cố lúc đang pha. Mọi trường hợp: bơm phải tắt, và kết quả ghi đúng lý do.

// pumpsOff kiểm tra sau khi mẻ dừng thì số gam trong khay không tăng nữa, tức là bơm đã tắt thật.
func (d *virtualDevice) pumpsOff() {
	d.t.Helper()
	read := func() (s struct{ TrayGram float64 }) {
		d.fleet.hub.latest(d.id, "telemetry", &s)
		return s
	}
	time.Sleep(1200 * time.Millisecond) // bằng 6 giây của máy: đủ một tin lúc rảnh
	first := read().TrayGram
	time.Sleep(2500 * time.Millisecond)
	if second := read().TrayGram; second > first+0.3 {
		d.t.Errorf("bơm vẫn chạy: khay từ %.1f lên %.1f g", first, second)
	}
}

func TestNghetOng(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.mix("w-1", 100, 0, 0, 200)
	d.waitLog("GPIO25 BẬT")
	time.Sleep(time.Second) // đã bơm được một ít
	d.do("nghet 1")
	got := d.batch("w-1")
	if got.State != "ERROR" || got.Error != "Nghet ong/het mau" || got.Gram[0] < 5 || got.Gram[0] > 150 {
		t.Errorf("nghẹt ống: %+v", got)
	}
	d.do("nghet 0") // ống thông lại thì máy cũng không được tự bơm tiếp
	d.pumpsOff()
	if open := openAlerts(d.fleet, d.id); len(open) != 1 || open[0] != "batch:Nghet ong/het mau" {
		t.Errorf("cảnh báo: %v", open)
	}
}

func TestNhacKhayGiuaMe(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.mix("w-1", 0, 100, 0, 200)
	d.waitLog("GPIO27 BẬT")
	time.Sleep(time.Second)
	d.do("khay 1")
	got := d.batch("w-1")
	if got.State != "ERROR" || got.Error != "Khay bi nhac ra" {
		t.Errorf("nhấc khay: %+v", got)
	}
	if got.Gram[1] < 5 || got.Gram[1] > 150 { // số gam trước lúc nhấc, không phải số âm vì cân nhẹ đi
		t.Errorf("số gam đã bơm: %.1f", got.Gram[1])
	}
	d.pumpsOff()
	d.mixRaw("w-2", 0, 100, 0, 30)
	d.waitLog("Từ chối lệnh: Chua dat khay")
}

// Tuột dây từ Nano giữa mẻ: ESP32 không còn biết số cân nên phải tắt bơm, không được bơm mò.
func TestTuotDayNano(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.mix("w-1", 100, 0, 0, 200)
	d.waitLog("GPIO25 BẬT")
	time.Sleep(time.Second)
	d.do("nano 0")
	got := d.batch("w-1")
	if got.State != "ERROR" || got.Error != "Mat so can" || got.Gram[0] < 5 || got.Gram[0] > 150 {
		t.Errorf("tuột dây: %+v", got)
	}
	d.mixRaw("w-2", 100, 0, 0, 30)
	d.waitLog("Từ chối lệnh: Mat so can")
	d.calibrate("zero", 0, 0)
	d.waitFor("từ chối hiệu chuẩn", func() bool { return strings.Count(d.log(), "Từ chối lệnh: Mat so can") == 2 })

	d.do("nano 1") // cắm lại: số cân thật hiện ra, bơm không được tự chạy tiếp
	d.pumpsOff()
	empty := strings.Count(d.log(), "khay trống")
	d.do("khay 0")
	d.waitFor("khay trống trở lại", func() bool { return strings.Count(d.log(), "khay trống") > empty })
	d.mixRaw("w-3", 100, 0, 0, 30)
	if got := d.batch("w-3"); got.State != "DONE" {
		t.Errorf("mẻ sau khi cắm lại dây: %+v", got)
	}
}

// Máy đang rảnh mà mất số cân thì web cũng phải thấy, không đợi đến lúc pha. Có số lại thì tự hết.
func TestMatSoCanLucRanh(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.waitLog("khay trống")
	shown := func() string {
		var s struct{ Error string }
		d.fleet.hub.latest(d.id, "telemetry", &s)
		return s.Error
	}
	d.do("nano 0")
	d.waitFor("web thấy lỗi", func() bool { return shown() == "Mat so can" })
	d.do("nano 1")
	d.waitFor("hết lỗi", func() bool { return shown() == "" })
}

// Dây nhiễu làm hỏng một phần ba số dòng, số cân trong dòng hỏng vọt lên hàng triệu: phải bỏ đúng các dòng đó.
func TestDayNanoNhieu(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.waitLog("khay trống")
	d.do("nhieu 1")
	d.mix("w-1", 50, 50, 0, 60)
	if got := d.batch("w-1"); got.State != "DONE" || !near(got.Gram[0], 30, 1.5) || !near(got.Gram[1], 30, 1.5) {
		t.Errorf("mẻ pha lúc dây nhiễu: %+v", got)
	}
}

// Motor bị kẹt: driver báo quá tải liên tục thì dừng mẻ.
func TestDriverQuaTai(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.mix("w-1", 100, 0, 0, 200)
	d.waitLog("GPIO25 BẬT")
	d.do("driver 1")
	if got := d.batch("w-1"); got.State != "ERROR" || got.Error != "Driver qua tai" {
		t.Errorf("driver quá tải: %+v", got)
	}
	d.pumpsOff()
}

func TestThieuMau(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	d.waitLog("khay trống")
	d.do("vang 18.5") // còn khoảng 8%, 60 g; trừ 50 g luôn chừa lại
	time.Sleep(2 * time.Second)
	d.mix("w-1", 50, 0, 50, 60)
	if got := d.batch("w-1"); got.State != "ERROR" || got.Error != "Thieu mau vang" || got.Gram != [3]float64{} {
		t.Errorf("thiếu vàng thì chưa được bơm màu nào: %+v", got)
	}
	d.mix("w-2", 100, 0, 0, 30) // không dùng vàng thì vẫn pha được
	if got := d.batch("w-2"); got.State != "DONE" {
		t.Errorf("mẻ không dùng vàng: %+v", got)
	}
}

// Server lưu rồi nhưng câu xác nhận không tới được máy: máy gửi lại nhiều lần, lịch sử vẫn chỉ một mẻ.
func TestMatXacNhanThiKhongTrung(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	repair := d.breakSaving()
	d.mix("w-1", 100, 0, 0, 30)
	d.waitLog("Tắt hết động cơ")
	time.Sleep(1500 * time.Millisecond) // máy đã gửi ít nhất hai lần
	if strings.Contains(d.log(), "Server đã lưu mẻ") {
		t.Fatal("server chưa lưu mà đã xác nhận")
	}
	d.powerOff() // mất điện trong lúc chờ
	repair()

	d.powerOn()
	d.batch("w-1")
	d.waitLog("Server đã lưu mẻ")
	for range 3 { // tin cũ còn trôi nổi trên mạng tới muộn
		d.fleet.receive(d.id, "result", []byte(`{"commandId":"w-1","label":"khac","state":"ERROR"}`))
	}
	list, _ := d.fleet.store.deviceBatches(d.id)
	if len(list) != 1 || list[0].State != "DONE" {
		t.Errorf("phải đúng một mẻ, giữ kết quả đầu tiên: %+v", list)
	}
	// Tin tới muộn không được bật lại cảnh báo
	if open := openAlerts(d.fleet, d.id); len(open) != 0 {
		t.Errorf("cảnh báo thừa: %v", open)
	}
}
