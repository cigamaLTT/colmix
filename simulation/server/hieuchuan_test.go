package main

import (
	"encoding/json"
	"testing"
)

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
