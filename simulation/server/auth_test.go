package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
)

func init() { passwordCost = bcrypt.MinCost }

const testPassword = "mat-khau-thu"

// site là cả server chạy thật trên một cổng tự chọn, dùng để thử như một trình duyệt.
type site struct {
	t     *testing.T
	url   string
	fleet *Fleet
	store *Store
}

func testSite(t *testing.T) *site {
	t.Helper()
	fleet := testFleet(t)
	server := httptest.NewServer(newAPI(fleet.store, fleet.hub, fleet))
	t.Cleanup(server.Close)
	if _, err := fleet.store.addUser("goc", testPassword, "admin"); err != nil { // luôn phải có một quản trị viên
		t.Fatal(err)
	}
	return &site{t, server.URL, fleet, fleet.store}
}

// browser là một trình duyệt có cookie riêng.
type browser struct {
	*site
	client *http.Client
}

func (s *site) browser() *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{s, &http.Client{Jar: jar}}
}

// user tạo một tài khoản đã đổi mật khẩu, được giao các máy này, rồi đăng nhập.
func (s *site) user(name, role string, devices ...string) *browser {
	s.t.Helper()
	id, err := s.store.addUser(name, testPassword, role)
	if err != nil {
		s.t.Fatal(err)
	}
	if err := s.store.updateUser(User{ID: id, Role: role, Devices: devices}); err != nil {
		s.t.Fatal(err)
	}
	s.store.setPassword(id, testPassword, false)
	b := s.browser()
	b.want(200, "POST", "/api/login", `{"name":"`+name+`","password":"`+testPassword+`"}`)
	return b
}

func (b *browser) call(method, path, body string, headers ...string) (int, string) {
	b.t.Helper()
	request, _ := http.NewRequest(method, b.url+path, strings.NewReader(body))
	for i := 0; i < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}
	response, err := b.client.Do(request)
	if err != nil {
		b.t.Fatal(err)
	}
	defer response.Body.Close()
	text, _ := io.ReadAll(response.Body)
	return response.StatusCode, strings.TrimSpace(string(text))
}

func (b *browser) want(code int, method, path, body string, headers ...string) string {
	b.t.Helper()
	got, text := b.call(method, path, body, headers...)
	if got != code {
		b.t.Errorf("%s %s: cần mã %d, nhận %d (%s)", method, path, code, got, text)
	}
	return text
}

// listen mở WebSocket bằng cookie của trình duyệt này, gom mọi tin nhận được vào kênh. Bị ngắt thì đóng kênh.
func (b *browser) listen(path string) (chan Event, error) {
	header := http.Header{}
	request, _ := http.NewRequest("GET", b.url, nil)
	for _, cookie := range b.client.Jar.Cookies(request.URL) {
		header.Add("Cookie", cookie.String())
	}
	conn, _, err := websocket.DefaultDialer.Dial(strings.Replace(b.url, "http", "ws", 1)+path, header)
	if err != nil {
		return nil, err
	}
	b.t.Cleanup(func() { conn.Close() })
	events := make(chan Event, 1000)
	go func() {
		defer close(events)
		for {
			var e Event
			if conn.ReadJSON(&e) != nil {
				return
			}
			events <- e
		}
	}()
	return events, nil
}

// Các địa chỉ dành cho người được giao máy, và các địa chỉ chỉ dành cho quản trị viên.
var deviceRoutes = [][2]string{{"POST", "/mix"}, {"POST", "/stop"}, {"POST", "/tray"}}
var adminRoutes = [][2]string{
	{"POST", "/api/devices"}, {"PATCH", "/api/devices/may-01"}, {"DELETE", "/api/devices/may-01"}, {"POST", "/api/devices/may-01/key"},
	{"GET", "/api/users"}, {"POST", "/api/users"}, {"PUT", "/api/users/1"}, {"POST", "/api/users/1/password"}, {"GET", "/api/audit"},
}

func TestNguoiPhaKhongDungDuocMayNgoaiQuyen(t *testing.T) {
	s := testSite(t)
	mine, other := newFakeDevice(t, s.fleet, "Máy của Lan"), newFakeDevice(t, s.fleet, "Máy khác")
	lan := s.user("lan", "operator", mine.id)
	eventually(t, "hai máy nối vào", func() bool { return s.fleet.broker.connected(mine.id) && s.fleet.broker.connected(other.id) })

	// Danh sách chỉ có máy của mình
	if text := lan.want(200, "GET", "/api/devices", ""); !strings.Contains(text, mine.id) || strings.Contains(text, other.id) {
		t.Errorf("danh sách máy sai: %s", text)
	}
	// Gọi thẳng API của máy khác, và của máy không có thật
	for _, route := range deviceRoutes {
		lan.want(403, route[0], "/api/devices/"+other.id+route[1], `{}`)
		lan.want(403, route[0], "/api/devices/may-99"+route[1], `{}`)
	}
	// Dùng máy của mình thì được
	lan.want(200, "POST", "/api/devices/"+mine.id+"/stop", `{}`)
	if got := mine.next(); got != `{"action":"stop"}` {
		t.Errorf("máy nhận %s", got)
	}

	// WebSocket: xem tất cả, hay cố tình xem máy khác, đều không thấy tin của máy khác
	for _, path := range []string{"/ws", "/ws?may=" + other.id, "/ws?may=" + mine.id} {
		events, err := lan.listen(path)
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
		other.publish(topicRoot+other.id+"/telemetry", `{"state":"IDLE"}`)
		other.publish(topicRoot+other.id+"/log", `bí mật`)
		mine.publish(topicRoot+mine.id+"/telemetry", `{"state":"IDLE"}`)
		time.Sleep(200 * time.Millisecond)
		seen := 0
		for len(events) > 0 {
			if e := <-events; e.Device != mine.id {
				t.Errorf("%s lộ tin của máy khác: %+v", path, e)
			}
			seen++
		}
		if (seen == 0) != strings.HasSuffix(path, other.id) {
			t.Errorf("%s nhận %d tin", path, seen)
		}
	}
	select {
	case got := <-other.commands:
		t.Errorf("máy khác nhận được lệnh: %s", got)
	default:
	}
}

func TestNguoiPhaKhongLamViecQuanTri(t *testing.T) {
	s := testSite(t)
	s.fleet.add("A")
	s.user("sep", "admin")
	lan := s.user("lan", "operator", "may-01")
	for _, route := range adminRoutes {
		lan.want(403, route[0], route[1], `{}`)
	}
	guest := s.browser()
	routes := append([][2]string{{"GET", "/api/me"}, {"GET", "/api/devices"}, {"GET", "/api/batches"}, {"GET", "/api/batches.csv"}, {"GET", "/api/recipes"}, {"POST", "/api/recipes"}, {"DELETE", "/api/recipes/1"}, {"POST", "/api/password"}, {"GET", "/ws"}}, adminRoutes...)
	for _, route := range deviceRoutes {
		routes = append(routes, [2]string{route[0], "/api/devices/may-01" + route[1]})
	}
	for _, route := range routes {
		guest.want(401, route[0], route[1], `{}`)
	}
}

func TestDoiQuyenCoTacDungNgay(t *testing.T) {
	s := testSite(t)
	a := newFakeDevice(t, s.fleet, "A")
	admin, lan := s.user("sep", "admin"), s.user("lan", "operator", a.id) // người số 2 và số 3
	events, err := lan.listen("/ws")
	if err != nil {
		t.Fatal(err)
	}
	closed := func() bool {
		for {
			select {
			case _, open := <-events:
				if !open {
					return true
				}
			default:
				return false
			}
		}
	}

	admin.want(200, "PUT", "/api/users/3", `{"role":"operator","devices":[]}`) // thôi giao máy
	eventually(t, "trang đang mở bị ngắt", closed)
	lan.want(403, "POST", "/api/devices/"+a.id+"/stop", `{}`)
	lan.want(200, "GET", "/api/me", "")

	admin.want(200, "PUT", "/api/users/3", `{"role":"operator","disabled":true}`) // khóa tài khoản
	lan.want(401, "GET", "/api/me", "")
	lan.want(401, "POST", "/api/login", `{"name":"lan","password":"`+testPassword+`"}`)

	admin.want(200, "PUT", "/api/users/1", `{"role":"admin","disabled":true}`)
	admin.want(409, "PUT", "/api/users/2", `{"role":"operator"}`) // tự bỏ quyền của quản trị viên cuối cùng
	log := admin.want(200, "GET", "/api/audit", "")
	if strings.Count(log, "sửa người dùng") != 3 || strings.Contains(log, testPassword) {
		t.Errorf("nhật ký quản trị sai: %s", log)
	}
}

func TestPhienVaMatKhau(t *testing.T) {
	s := testSite(t)
	phone := s.user("lan", "admin")
	laptop := s.browser()
	login := `{"name":"LAN","password":"` + testPassword + `"}` // không phân biệt hoa thường
	laptop.want(200, "POST", "/api/login", login)

	// Đổi mật khẩu thì nơi khác bị đăng xuất, nơi đang đổi thì không
	laptop.want(403, "POST", "/api/password", `{"old":"sai","new":"mat-khau-moi"}`)
	laptop.want(400, "POST", "/api/password", `{"old":"`+testPassword+`","new":"ngan"}`)
	laptop.want(200, "POST", "/api/password", `{"old":"`+testPassword+`","new":"mat-khau-moi"}`)
	laptop.want(200, "GET", "/api/me", "")
	phone.want(401, "GET", "/api/me", "")
	phone.want(401, "POST", "/api/login", login)

	// Đăng xuất thì cookie cũ hết dùng được, kể cả khi ai đó đã chép lại
	address, _ := http.NewRequest("GET", s.url, nil)
	stolen := laptop.client.Jar.Cookies(address.URL)[0].String()
	laptop.want(200, "POST", "/api/logout", "")
	laptop.want(401, "GET", "/api/me", "", "Cookie", stolen)

	// Phiên hết hạn
	phone.want(200, "POST", "/api/login", `{"name":"lan","password":"mat-khau-moi"}`)
	s.store.db.Exec(`UPDATE sessions SET expires_at = ?`, time.Now().Unix()-1)
	phone.want(401, "GET", "/api/me", "")

	// Database không giữ mật khẩu hay mã phiên ở dạng đọc được
	var hash string
	s.store.db.QueryRow(`SELECT password_hash FROM users WHERE name = 'lan'`).Scan(&hash)
	if !strings.HasPrefix(hash, "$2a$") {
		t.Errorf("mật khẩu chưa băm bằng bcrypt: %s", hash)
	}
}

func TestMatKhauDuocCapPhaiDoi(t *testing.T) {
	s := testSite(t)
	s.store.addUser("moi", testPassword, "admin")
	b := s.browser()
	b.want(200, "POST", "/api/login", `{"name":"moi","password":"`+testPassword+`"}`)
	b.want(200, "GET", "/api/me", "")
	b.want(403, "GET", "/api/devices", "")
	b.want(403, "POST", "/api/users", `{}`)
	b.want(400, "POST", "/api/password", `{"old":"`+testPassword+`","new":"`+testPassword+`"}`)
	b.want(200, "POST", "/api/password", `{"old":"`+testPassword+`","new":"mat-khau-moi"}`)
	b.want(200, "GET", "/api/devices", "")
}

func TestDoMatKhauHangLoat(t *testing.T) {
	s := testSite(t)
	s.user("lan", "operator")
	var wrong sync.Map
	var wait sync.WaitGroup
	for i := range 30 { // gửi cùng lúc, không chờ nhau
		wait.Go(func() {
			code, _ := s.browser().call("POST", "/api/login", `{"name":"lan","password":"sai-roi-nhe"}`)
			wrong.Store(i, code)
		})
	}
	wait.Wait()
	count := map[int]int{}
	wrong.Range(func(_, code any) bool { count[code.(int)]++; return true })
	if count[401] > loginsPerName || count[429] < 30-loginsPerName {
		t.Errorf("số lần theo mã trả lời: %v", count)
	}
	// Hết lượt thì mật khẩu đúng cũng phải chờ; người khác vẫn đăng nhập được
	s.browser().want(429, "POST", "/api/login", `{"name":"lan","password":"`+testPassword+`"}`)
	s.user("binh", "operator")
}

func TestChanYeuCauTuTrangKhac(t *testing.T) {
	s := testSite(t)
	admin := s.user("sep", "admin")
	for _, headers := range [][]string{
		{"Sec-Fetch-Site", "cross-site"},
		{"Origin", "https://trang-xau.example"},
	} {
		admin.want(403, "POST", "/api/devices", `{"name":"x"}`, headers...)
	}
	admin.want(200, "POST", "/api/devices", `{"name":"x"}`, "Sec-Fetch-Site", "same-origin")
	admin.want(403, "GET", "/ws", "", "Connection", "Upgrade", "Upgrade", "websocket",
		"Sec-WebSocket-Version", "13", "Sec-WebSocket-Key", "AAAAAAAAAAAAAAAAAAAAAA==", "Origin", "https://trang-xau.example")
}

func TestLichSuGhiAiPha(t *testing.T) {
	s := testSite(t)
	d := newFakeDevice(t, s.fleet, "A")
	lan := s.user("lan", "operator", d.id)
	eventually(t, "máy sẵn sàng", func() bool { return s.fleet.broker.connected(d.id) })
	lan.want(200, "POST", "/api/devices/"+d.id+"/mix", `{"label":"Cam","c":0,"m":30,"y":70,"totalGram":100}`)
	var command MixCommand
	json.Unmarshal([]byte(d.next()), &command)
	d.publish(topicRoot+d.id+"/result", `{"commandId":"`+command.CommandID+`","state":"DONE"}`)
	d.publish(topicRoot+d.id+"/result", `{"commandId":"l-1","state":"DONE"}`) // bấm nút trên máy

	var list []Result
	eventually(t, "hai mẻ", func() bool {
		json.Unmarshal([]byte(lan.want(200, "GET", "/api/batches?device="+d.id, "")), &list)
		return len(list) == 2
	})
	users := []string{list[0].User, list[1].User}
	slices.Sort(users)
	if !slices.Equal(users, []string{"", "lan"}) {
		t.Errorf("người pha: %q", users)
	}
}

func TestServerChanLenhPhaSai(t *testing.T) {
	s := testSite(t)
	d := newFakeDevice(t, s.fleet, "A")
	lan := s.user("lan", "operator", d.id)
	eventually(t, "máy sẵn sàng", func() bool { return s.fleet.broker.connected(d.id) })
	for _, body := range []string{
		`{"c":100,"m":0,"y":0,"totalGram":29}`, `{"c":100,"m":0,"y":0,"totalGram":301}`, `{"c":100,"m":0,"y":0,"totalGram":-50}`,
		`{"c":100,"m":0,"y":0}`, `{"totalGram":100}`, `{"c":50,"m":0,"y":0,"totalGram":100}`,
		`{"c":150,"m":-50,"y":0,"totalGram":100}`, `{"c":60,"m":60,"y":0,"totalGram":100}`,
		`{"c":100,"m":0,"y":0,"totalGram":100,"label":"tên dài hơn mười sáu"}`, `không phải JSON`,
	} {
		lan.want(400, "POST", "/api/devices/"+d.id+"/mix", body)
	}
	for _, total := range []string{"30", "300"} {
		lan.want(200, "POST", "/api/devices/"+d.id+"/mix", `{"c":33,"m":33,"y":34,"totalGram":`+total+`}`)
		d.next()
	}
	if len(d.commands) != 0 {
		t.Error("lệnh sai vẫn tới máy")
	}
}

// Một trang mở WebSocket rồi không đọc gì (mạng treo) không được làm chậm trang khác.
func TestTrangChamKhongCanTrangKhac(t *testing.T) {
	s := testSite(t)
	admin := s.user("sep", "admin")
	fast, err := admin.listen("/ws")
	if err != nil {
		t.Fatal(err)
	}
	header := http.Header{}
	address, _ := http.NewRequest("GET", s.url, nil)
	header.Add("Cookie", admin.client.Jar.Cookies(address.URL)[0].String())
	slow, _, err := websocket.DefaultDialer.Dial(strings.Replace(s.url, "http", "ws", 1)+"/ws", header)
	if err != nil {
		t.Fatal(err)
	}
	defer slow.Close()
	count := func() int { s.fleet.hub.mu.Lock(); defer s.fleet.hub.mu.Unlock(); return len(s.fleet.hub.clients) }
	eventually(t, "hai trang", func() bool { return count() == 2 })

	big := strings.Repeat("x", 20000) // 2000 tin x 20 KB: đầy bộ đệm mạng rồi đầy cả hàng đợi của trang chậm
	received := 0
	worst := time.Duration(0)
	for range 2000 {
		start := time.Now()
		s.fleet.hub.send("may-01", "reply", big)
		worst = max(worst, time.Since(start))
		<-fast
		received++
	}
	if worst > 500*time.Millisecond {
		t.Errorf("gửi một tin mất tới %v", worst)
	}
	eventually(t, "trang chậm bị ngắt", func() bool { return count() == 1 })
	if received != 2000 {
		t.Errorf("trang nhanh nhận %d tin", received)
	}
}

func TestLichSuLocVaXuatCSV(t *testing.T) {
	s := testSite(t)
	a, _, _ := s.fleet.add("A")
	b, _, _ := s.fleet.add("B")
	lan := s.user("lan", "operator", a)
	admin := s.user("sep", "admin")
	day := time.Date(2026, 12, 1, 23, 30, 0, 0, time.Local)
	for i := range 60 {
		s.store.saveResult(Result{Device: a, CommandID: fmt.Sprint("a-", i), Label: "Cam", State: "DONE", EndedAt: day.Unix()}) // cùng một giây
	}
	s.store.saveResult(Result{Device: a, CommandID: "a-loi", Label: "=1+1", State: "ERROR", EndedAt: day.AddDate(0, 0, 1).Unix()})
	s.store.saveResult(Result{Device: b, CommandID: "b-0", Label: "Tim", State: "DONE", EndedAt: day.Unix()})

	get := func(who *browser, query string) (list []Result) {
		json.Unmarshal([]byte(who.want(200, "GET", "/api/batches?"+query, "")), &list)
		return list
	}
	// "Xem thêm" đi hết danh sách, không sót và không lặp, dù nhiều mẻ xong cùng một giây
	seen := map[string]bool{}
	for query := ""; ; {
		page := get(lan, query)
		if len(page) == 0 {
			break
		}
		for _, r := range page {
			seen[r.CommandID] = true
		}
		last := page[len(page)-1]
		query = "before=" + url.QueryEscape(last.FinishedAt+last.Device+last.CommandID)
	}
	if len(seen) != 61 || seen["b-0"] {
		t.Errorf("người pha thấy %d mẻ, cần 61 mẻ của máy A", len(seen))
	}
	if n := len(get(admin, "device="+b)); n != 1 {
		t.Errorf("quản trị viên thấy %d mẻ của máy B", n)
	}
	if n := len(get(lan, "state=ERROR")); n != 1 {
		t.Errorf("lọc theo lỗi: %d mẻ", n)
	}
	if n := len(get(lan, "from=2026-12-02&to=2026-12-02")); n != 1 {
		t.Errorf("lọc theo ngày: %d mẻ", n)
	}
	if n := len(get(lan, "to=2026-12-01")); n != 50 {
		t.Errorf("mỗi trang %d mẻ, cần 50", n)
	}
	lan.want(403, "GET", "/api/batches?device="+b, "")
	lan.want(403, "GET", "/api/batches.csv?device="+b, "")

	csv := lan.want(200, "GET", "/api/batches.csv", "")
	if strings.Count(csv, "\n") != 61 || !strings.Contains(csv, "'=1+1") || strings.Contains(csv, "b-0") {
		t.Errorf("CSV sai:\n%.500s", csv)
	}
}
