package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// Máy mới tinh: cài đặt qua trang web của máy rồi nối được. Sau đó giữ nút BOOT để vào lại, chỉ đổi Wi-Fi.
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
	read := func(response *http.Response, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		text, _ := io.ReadAll(response.Body)
		return string(text)
	}
	post := func(wifi, pass, code string, more ...string) string {
		t.Helper()
		form := url.Values{"wifi": {wifi}, "pass": {pass}, "code": {code}}
		if len(more) > 0 {
			form.Set(more[0], "1")
		}
		return read(http.PostForm(page, form))
	}
	// try bấm Lưu rồi chờ máy thử nối xong, như trang "đang thử" vẫn làm. Trả về trang kết quả.
	try := func(wifi, pass, code string) string {
		t.Helper()
		if text := post(wifi, pass, code); !strings.Contains(text, "Đang thử nối Wi-Fi") {
			t.Fatalf("phải hiện trang đang thử, nhận:\n%s", text)
		}
		d.waitFor("thử Wi-Fi xong", func() bool { return read(http.Get(page+"xong")) == "1" })
		return read(http.Get(page))
	}

	d.setup, d.flash = "", t.TempDir() // như vừa mới nạp firmware
	d.powerOn(portal)
	d.waitLog("Trang cài đặt đang mở")
	d.waitLog("Ghi lên nhãn")
	label := d.label()

	if text := read(http.Get(page)); !strings.Contains(text, `<option value="Nhà &amp; vườn">`) ||
		strings.Count(text, "Quán") != 1 || strings.Contains(text, "<b>Quán") {
		t.Errorf("danh sách Wi-Fi thiếu, lặp, hoặc để lọt mã HTML:\n%s", text)
	}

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
	// Wi-Fi sai thì báo ngay trên trang, giữ lại tên đã gõ, và không lưu gì
	for want, form := range map[string][2]string{
		"Không thấy Wi-Fi tên này": {"khong-co", "12345678"},
		"Kiểm tra lại mật khẩu":    {`Nhà "A"`, "sai-mat-khau"},
	} {
		text := try(form[0], form[1], code)
		if !strings.Contains(text, want) || !strings.Contains(text, "<form") {
			t.Errorf("cần báo %q và cho nhập lại, nhận:\n%s", want, text)
		}
		if _, err := os.Stat(d.flash + "/setup.json"); err == nil {
			t.Error("Wi-Fi sai mà vẫn lưu")
		}
	}
	if text := try("Nhà & vườn", "mật khẩu=1&2", code); !strings.Contains(text, "Wi-Fi và server đều nối được") {
		t.Fatalf("cài đặt đúng mà không được: %s", text)
	}
	d.waitFor("nối vào broker sau khi cài đặt", func() bool { return d.fleet.broker.connected(d.id) })

	// Giữ nút BOOT, để trống mã: chỉ đổi Wi-Fi, vẫn là máy cũ
	d.do("boot 1") // chạm nhầm thì không sao
	d.do("boot 4")
	d.waitFor("trang cài đặt mở lại", func() bool { return strings.Count(d.log(), "Trang cài đặt đang mở") == 2 })
	if again := d.label(); again != label {
		t.Errorf("tên Wi-Fi hoặc mật khẩu đổi từ %q sang %q, nhãn dán trên máy thành sai", label, again)
	}
	if text := post("Wi-Fi mới", "", "", "skip"); !strings.Contains(text, "Đã lưu, chưa thử nối") {
		t.Fatalf("chỉ đổi Wi-Fi mà không được: %s", text)
	}
	d.waitFor("nối lại", func() bool { return strings.Count(d.log(), "MQTT đã nối") == 2 })

	// Server tắt thì Wi-Fi vẫn được lưu, chỉ nhắc
	d.do("boot 4")
	d.waitFor("trang cài đặt mở lần ba", func() bool { return strings.Count(d.log(), "Trang cài đặt đang mở") == 3 })
	_, brokerPort, _ := net.SplitHostPort(d.fleet.broker.address)
	if text := try("Nhà", "12345678", strings.Replace(code, brokerPort, "1", 1)); !strings.Contains(text, "chưa tới được server") {
		t.Errorf("server tắt: %s", text)
	}
	if strings.Count(d.log(), "Giữ nút BOOT") != 2 {
		t.Error("chạm nhanh nút BOOT cũng làm máy khởi động lại")
	}
}

// label trả dòng cuối cùng cho biết phải ghi gì lên nhãn dán.
func (d *virtualDevice) label() string {
	_, last, _ := strings.Cut(d.log()[strings.LastIndex(d.log(), "Ghi lên nhãn"):], ": ")
	last, _, _ = strings.Cut(last, "\n")
	return last
}
