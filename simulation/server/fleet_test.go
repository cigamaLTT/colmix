package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func testFleet(t *testing.T) *Fleet {
	t.Helper()
	fleet, err := startFleet("127.0.0.1:0", testStore(t), newHub())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fleet.broker.server.Close() })
	return fleet
}

// dial nối vào broker như một máy, có thể cố tình dùng sai mã, khóa hay Last Will.
func dial(f *Fleet, clientID, user, key, will string) (mqtt.Client, error) {
	ca, _, err := f.store.authority()
	if err != nil {
		return nil, err
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	options := mqtt.NewClientOptions().AddBroker("ssl://" + f.broker.address).SetTLSConfig(&tls.Config{RootCAs: roots})
	options.SetClientID(clientID).SetUsername(user).SetPassword(key).SetAutoReconnect(false).SetConnectTimeout(2 * time.Second)
	if will != "" {
		options.SetWill(will, "offline", 1, true)
	}
	client := mqtt.NewClient(options)
	token := client.Connect()
	token.Wait()
	return client, token.Error()
}

// fakeDevice là một máy nối đúng cách, ghi lại các lệnh nó nhận.
type fakeDevice struct {
	mqtt.Client
	id, key  string
	commands chan string
}

func newFakeDevice(t *testing.T, f *Fleet, name string) *fakeDevice {
	t.Helper()
	id, key, err := f.add(name)
	if err != nil {
		t.Fatal(err)
	}
	client, err := dial(f, id, id, key, topicRoot+id+"/status")
	if err != nil {
		t.Fatalf("%s không nối được: %v", id, err)
	}
	t.Cleanup(func() { client.Disconnect(0) })
	d := &fakeDevice{client, id, key, make(chan string, 10)}
	client.Subscribe(topicRoot+id+"/cmd", 1, func(_ mqtt.Client, m mqtt.Message) { d.commands <- string(m.Payload()) }).Wait()
	return d
}

// next chờ lệnh kế tiếp gửi tới máy này.
func (d *fakeDevice) next() string {
	select {
	case command := <-d.commands:
		return command
	case <-time.After(2 * time.Second):
		return "không có lệnh nào"
	}
}

func (d *fakeDevice) publish(topic, payload string) { d.Publish(topic, 0, false, payload).Wait() }

// eventually chờ tối đa 2 giây cho điều kiện đúng.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 200 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("chờ mãi không thấy: %s", what)
}

func TestLenhDenDungMay(t *testing.T) {
	f := testFleet(t)
	devices := []*fakeDevice{newFakeDevice(t, f, "A"), newFakeDevice(t, f, "B"), newFakeDevice(t, f, "C")}
	for _, d := range devices {
		if err := f.send(d.id, MixCommand{Action: "mix", CommandID: "w-" + d.id}); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range devices {
		var got MixCommand
		json.Unmarshal([]byte(d.next()), &got)
		if got.CommandID != "w-"+d.id {
			t.Errorf("%s nhận lệnh %s", d.id, got.CommandID)
		}
		select {
		case extra := <-d.commands:
			t.Errorf("%s nhận thừa lệnh %s", d.id, extra)
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func TestKetQuaGhiDungMay(t *testing.T) {
	f := testFleet(t)
	a, b := newFakeDevice(t, f, "A"), newFakeDevice(t, f, "B")
	// A nói dối là B trong nội dung tin; server chỉ tin topic. Gửi ba lần như khi mất ack.
	for range 3 {
		a.publish(topicRoot+a.id+"/result", fmt.Sprintf(`{"device":%q,"commandId":"w-1","label":"Cam","state":"DONE"}`, b.id))
	}
	if ack := a.next(); ack != `{"action":"ack","commandId":"w-1"}` {
		t.Errorf("ack sai: %s", ack)
	}
	eventually(t, "mẻ của A", func() bool { list, _ := f.store.deviceBatches(a.id); return len(list) == 1 })
	if list, _ := f.store.deviceBatches(b.id); len(list) != 0 {
		t.Errorf("B có mẻ không phải của mình: %+v", list)
	}
}

func TestKhongGiaLamMayKhac(t *testing.T) {
	f := testFleet(t)
	a, b := newFakeDevice(t, f, "A"), newFakeDevice(t, f, "B")

	for name, c := range map[string]struct{ clientID, user, key, will string }{
		"khóa sai":             {a.id, a.id, "sai", ""},
		"khóa của A vào tên B": {b.id, b.id, a.key, ""},
		"client ID của B":      {b.id, a.id, a.key, ""},
		"Last Will thay cho B": {a.id, a.id, a.key, topicRoot + b.id + "/status"},
		"không có tài khoản":   {"x", "", "", ""},
		"máy không có thật":    {"may-99", "may-99", "", ""},
	} {
		if client, err := dial(f, c.clientID, c.user, c.key, c.will); err == nil {
			client.Disconnect(0)
			t.Errorf("%s mà vẫn nối được", name)
		}
	}

	// A gửi vào topic của B, và gửi lệnh cho chính mình
	a.publish(topicRoot+b.id+"/result", `{"commandId":"gia","state":"DONE"}`)
	a.publish(topicRoot+b.id+"/cmd", `{"action":"mix"}`)
	a.publish(topicRoot+a.id+"/cmd", `{"action":"mix"}`)
	// A nghe trộm lệnh của B
	for _, filter := range []string{topicRoot + b.id + "/cmd", topicRoot + "+/cmd", topicRoot + "#", "#", "$share/g/" + topicRoot + b.id + "/cmd"} {
		a.Subscribe(filter, 1, func(_ mqtt.Client, m mqtt.Message) { a.commands <- "nghe trộm " + m.Topic() }).Wait()
	}
	f.send(b.id, map[string]string{"action": "stop"})

	if got := b.next(); got != `{"action":"stop"}` {
		t.Errorf("B nhận %s", got)
	}
	time.Sleep(200 * time.Millisecond)
	if len(a.commands) != 0 || len(b.commands) != 0 {
		t.Errorf("lệnh lọt: A có %d, B có %d", len(a.commands), len(b.commands))
	}
	if list, _ := f.store.deviceBatches(b.id); len(list) != 0 {
		t.Errorf("A ghi được mẻ giả cho B: %+v", list)
	}
}

func TestThuHoiVaCapLaiKhoa(t *testing.T) {
	f := testFleet(t)
	a, b := newFakeDevice(t, f, "A"), newFakeDevice(t, f, "B") // thêm lúc broker đang chạy

	if err := f.revoke(a.id); err != nil {
		t.Fatal(err)
	}
	eventually(t, "A bị ngắt", func() bool { return !a.IsConnected() })
	if _, err := dial(f, a.id, a.id, a.key, ""); err == nil {
		t.Error("máy đã thu hồi vẫn nối lại được")
	}
	if err := f.send(a.id, "x"); err != errOffline {
		t.Errorf("gửi lệnh cho máy đã thu hồi: %v", err)
	}
	if !b.IsConnected() {
		t.Error("thu hồi A làm B mất kết nối")
	}

	key, err := f.renewKey(a.id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dial(f, a.id, a.id, a.key, ""); err == nil {
		t.Error("khóa cũ vẫn dùng được")
	}
	if _, err := dial(f, a.id, a.id, key, ""); err != nil {
		t.Errorf("khóa mới không dùng được: %v", err)
	}
}
