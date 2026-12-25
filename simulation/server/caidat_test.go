package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Máy mới tinh: chưa cài đặt vẫn pha được bằng nút, rồi cài đặt qua trang web của máy,
// nối được và gửi lên cả mẻ đã pha lúc trước. Sau đó vào lại trang cài đặt để chỉ đổi Wi-Fi.
func TestCaiDatLanDau(t *testing.T) {
	d := newVirtualDevice(t, testFleet(t), "A")
	code := d.setup
	d.powerOff()
	eventually(t, "máy rời đi", func() bool { return !d.fleet.broker.connected(d.id) })

	listener, _ := net.Listen("tcp", "127.0.0.1:0") // mượn một cổng còn trống
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	page := fmt.Sprintf("http://127.0.0.1:%d/", port)
	portal := fmt.Sprintf("TRANG_CAI_DAT=%d", port)
	post := func(wifi, pass, code string) string {
		t.Helper()
		response, err := http.PostForm(page, url.Values{"wifi": {wifi}, "pass": {pass}, "code": {code}})
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		text, _ := io.ReadAll(response.Body)
		return string(text)
	}

	d.setup, d.flash = "", t.TempDir() // như vừa mới nạp firmware
	d.powerOn(portal)
	d.waitLog("Trang cài đặt đang mở")
	d.do("nut 14")
	d.waitLog("GPIO27 BẬT")

	for want, form := range map[string][3]string{
		"Chưa nhập tên Wi-Fi":        {"", "12345678", code},
		"Mật khẩu Wi-Fi phải từ 8":   {"Nhà", "123", code},
		"Mã cài đặt không đúng":      {"Nhà", "12345678", code[:50]},
		"Mã cài đặt thiếu thông tin": {"Nhà", "12345678", `{"id":"may-01"}`},
	} {
		if text := post(form[0], form[1], form[2]); !strings.Contains(text, want) {
			t.Errorf("cần báo %q, nhận:\n%s", want, text)
		}
	}
	if text := post("Nhà & vườn", "mật khẩu=1&2", code); !strings.Contains(text, "Đã lưu") {
		t.Fatalf("cài đặt đúng mà không được: %s", text)
	}
	d.waitFor("nối vào broker sau khi cài đặt", func() bool { return d.fleet.broker.connected(d.id) })
	d.waitFor("mẻ pha trước khi cài đặt", func() bool {
		list, _ := d.fleet.store.deviceBatches(d.id)
		return len(list) == 1 && list[0].State == "DONE" // đang pha dở thì chờ xong mới khởi động lại
	})

	// Vào lại bằng cách giữ nút, để trống mã: chỉ đổi Wi-Fi, vẫn là máy cũ
	d.powerOff()
	eventually(t, "máy rời đi", func() bool { return !d.fleet.broker.connected(d.id) })
	d.powerOn(portal, "GIU_NUT=1")
	d.waitFor("trang cài đặt mở lại", func() bool { return strings.Count(d.log(), "Trang cài đặt đang mở") == 2 })
	if text := post("Wi-Fi mới", "", ""); !strings.Contains(text, "Đã lưu") {
		t.Fatalf("chỉ đổi Wi-Fi mà không được: %s", text)
	}
	d.waitFor("nối lại", func() bool { return d.fleet.broker.connected(d.id) })
}
