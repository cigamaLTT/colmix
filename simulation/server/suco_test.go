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
	// Khóa bảng để server không lưu được, tức là không xác nhận
	d.fleet.store.db.Exec(`CREATE TRIGGER hong BEFORE INSERT ON batches BEGIN SELECT RAISE(ABORT, 'hỏng đĩa'); END`)
	d.mix("w-1", 100, 0, 0, 30)
	d.waitLog("Tắt hết động cơ")
	time.Sleep(1500 * time.Millisecond) // máy đã gửi ít nhất hai lần
	if strings.Contains(d.log(), "Server đã lưu mẻ") {
		t.Fatal("server chưa lưu mà đã xác nhận")
	}
	d.powerOff() // mất điện trong lúc chờ
	d.fleet.store.db.Exec(`DROP TRIGGER hong`)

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
