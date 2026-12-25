package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// openAlerts trả các cảnh báo đang mở của một máy, dạng "loại:chi tiết".
func openAlerts(f *Fleet, id string) []string {
	all, _ := f.store.alerts(User{Role: "admin"})
	list := []string{}
	for _, a := range all {
		if a.Device == id && a.EndedAt == "" {
			list = append(list, strings.TrimSuffix(a.Kind+":"+a.Detail, ":"))
		}
	}
	slices.Sort(list)
	return list
}

func wantAlerts(t *testing.T, f *Fleet, id string, want ...string) {
	t.Helper()
	if got := openAlerts(f, id); !slices.Equal(got, want) {
		t.Errorf("%s: cảnh báo đang mở %v, cần %v", id, got, want)
	}
}

func TestCanhBaoMucMau(t *testing.T) {
	f := testFleet(t)
	d := newFakeDevice(t, f, "A")
	levels := func(c, m, y int) {
		d.publish(topicRoot+d.id+"/telemetry", fmt.Sprintf(`{"level":[%d,%d,%d]}`, c, m, y))
		eventually(t, "mức màu mới", func() bool {
			var s struct{ Level []int }
			return f.hub.latest(d.id, "telemetry", &s) && slices.Equal(s.Level, []int{c, m, y})
		})
		f.checkAlerts(time.Now(), true)
	}
	levels(10, 80, 80)
	wantAlerts(t, f, d.id) // chưa biết chai chứa bao nhiêu gam thì chưa kết luận
	d.publish(topicRoot+d.id+"/config", `{"gramPerPercent":[7.8,7.8,20]}`)
	eventually(t, "hệ số", func() bool { var c struct{}; return f.hub.latest(d.id, "config", &c) })

	levels(10, 80, 10) // chai vàng to hơn: 10% vẫn còn 200 g
	wantAlerts(t, f, d.id, "low-c")
	levels(21, 80, 10) // 164 g: chưa châm hẳn thì vẫn báo
	wantAlerts(t, f, d.id, "low-c")
	levels(90, -1, 10)
	wantAlerts(t, f, d.id, "sensor-m")
	levels(90, 90, 90)
	wantAlerts(t, f, d.id)
}

func TestCanhBaoMatLienLac(t *testing.T) {
	f := testFleet(t)
	d := newFakeDevice(t, f, "A")
	never, _, _ := f.add("chưa lắp")
	now := time.Now()
	f.checkAlerts(now, true)
	d.Disconnect(0)
	eventually(t, "máy rời đi", func() bool { return !f.broker.connected(d.id) })

	f.checkAlerts(now.Add(30*time.Second), true)
	wantAlerts(t, f, d.id) // mới mất 30 giây
	f.checkAlerts(now.Add(5*time.Minute), false)
	wantAlerts(t, f, d.id) // server vừa bật, chờ máy nối lại đã
	f.checkAlerts(now.Add(5*time.Minute), true)
	f.checkAlerts(now.Add(6*time.Minute), true)
	wantAlerts(t, f, d.id, "offline")
	wantAlerts(t, f, never)
	if all, _ := f.store.alerts(User{Role: "admin"}); len(all) != 1 {
		t.Errorf("báo %d lần, cần 1", len(all))
	}
	if err := f.revoke(d.id); err != nil {
		t.Fatal(err)
	}
	wantAlerts(t, f, d.id) // máy không dùng nữa
}

func TestCanhBaoMeLoi(t *testing.T) {
	s := testSite(t)
	d, other := newFakeDevice(t, s.fleet, "A"), newFakeDevice(t, s.fleet, "B")
	lan := s.user("lan", "operator", d.id)
	send := func(id, state, err string) {
		d.publish(topicRoot+d.id+"/result", fmt.Sprintf(`{"commandId":%q,"label":"Cam","state":%q,"error":%q}`, id, state, err))
		d.next() // chờ server xác nhận
	}
	send("w-1", "ERROR", "Nghet ong/het mau")
	eventually(t, "cảnh báo", func() bool { return len(openAlerts(s.fleet, d.id)) == 1 })
	wantAlerts(t, s.fleet, d.id, "batch:Nghet ong/het mau")

	lan.want(200, "POST", "/api/devices/"+d.id+"/seen", "")
	lan.want(403, "POST", "/api/devices/"+other.id+"/seen", "")
	wantAlerts(t, s.fleet, d.id)
	send("w-1", "ERROR", "Nghet ong/het mau") // máy gửi trùng vì chưa nhận được xác nhận
	send("w-2", "STOPPED", "")
	time.Sleep(50 * time.Millisecond)
	wantAlerts(t, s.fleet, d.id)

	send("w-3", "POWER_LOSS", "")
	eventually(t, "cảnh báo mất điện", func() bool { return len(openAlerts(s.fleet, d.id)) == 1 })
	send("w-4", "DONE", "")
	eventually(t, "hết cảnh báo", func() bool { return len(openAlerts(s.fleet, d.id)) == 0 })

	s.fleet.startAlert(other.id, alertOffline, "")
	if text := lan.want(200, "GET", "/api/alerts", ""); strings.Contains(text, other.id) || !strings.Contains(text, "POWER_LOSS") {
		t.Errorf("lan phải chỉ thấy cảnh báo của máy mình: %s", text)
	}
}
