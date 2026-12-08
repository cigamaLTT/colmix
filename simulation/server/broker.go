package main

import (
	"crypto/tls"
	"log/slog"
	"os"
	"strings"

	mqtt "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/listeners"
	"github.com/mochi-mqtt/server/v2/packets"
)

// Mỗi máy có các topic riêng: colmix/<mã máy>/<loại tin>
const topicRoot = "colmix/"

// Máy được gửi các loại tin này, và chỉ được nghe "cmd".
var deviceSends = map[string]bool{
	"telemetry": true, "result": true, "status": true, "log": true, "reply": true, "config": true,
}

// Broker là MQTT broker chạy ngay trong server. Nhờ vậy thêm hay thu hồi máy có tác dụng ngay.
type Broker struct {
	server  *mqtt.Server
	address string // địa chỉ đang nghe, dùng khi test với cổng tự chọn
}

// startBroker mở broker. allowed cho biết một máy có được dùng không, và khóa có đúng không.
// receive nhận mọi tin máy gửi lên, kèm mã máy và loại tin.
func startBroker(address string, tlsConfig *tls.Config, checkKey func(id, key string) bool, allowed func(id string) bool,
	receive func(id, kind string, payload []byte)) (*Broker, error) {

	limits := mqtt.NewDefaultServerCapabilities()
	limits.MaximumPacketSize = 4096 // tin dài nhất của máy khoảng 500 byte
	server := mqtt.New(&mqtt.Options{
		InlineClient: true, // để server gửi, nhận tin mà không cần tự nối vào chính mình
		Capabilities: limits,
		Logger:       slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})),
	})
	server.AddHook(&gate{checkKey: checkKey, allowed: allowed}, nil)

	listener := listeners.NewTCP(listeners.Config{ID: "mqtt", Address: address, TLSConfig: tlsConfig})
	if err := server.AddListener(listener); err != nil {
		return nil, err
	}
	err := server.Subscribe(topicRoot+"#", 1, func(_ *mqtt.Client, _ packets.Subscription, pk packets.Packet) {
		id, kind, _ := strings.Cut(strings.TrimPrefix(pk.TopicName, topicRoot), "/")
		if deviceSends[kind] { // bỏ qua "cmd" do chính server gửi
			receive(id, kind, pk.Payload)
		}
	})
	if err != nil {
		return nil, err
	}
	return &Broker{server, listener.Address()}, server.Serve()
}

// send gửi lệnh xuống một máy với QoS 1.
func (b *Broker) send(id string, payload []byte) error {
	return b.server.Publish(topicRoot+id+"/cmd", payload, false, 1)
}

// connected cho biết máy có nhận được lệnh ngay lúc này không. Vừa nối vào mà chưa kịp đăng ký nghe "cmd"
// thì chưa tính, vì lệnh gửi lúc đó sẽ rơi mất.
func (b *Broker) connected(id string) bool {
	client, ok := b.server.Clients.Get(id)
	if !ok || client.Closed() {
		return false
	}
	_, listening := client.State.Subscriptions.Get(topicRoot + id + "/cmd")
	return listening
}

func (b *Broker) disconnect(id string) {
	if client, ok := b.server.Clients.Get(id); ok {
		b.server.DisconnectClient(client, packets.ErrNotAuthorized)
	}
}

// gate là người gác cổng của broker: ai được nối vào, và được dùng topic nào.
type gate struct {
	mqtt.HookBase
	checkKey func(id, key string) bool
	allowed  func(id string) bool
}

func (g *gate) ID() string { return "gate" }

func (g *gate) Provides(event byte) bool {
	return event == mqtt.OnConnectAuthenticate || event == mqtt.OnACLCheck
}

// OnConnectAuthenticate chạy khi có máy nối vào. Tên tài khoản và client ID đều phải là mã máy:
// một máy chỉ có một kết nối, kết nối mới sẽ thay kết nối cũ.
func (g *gate) OnConnectAuthenticate(client *mqtt.Client, pk packets.Packet) bool {
	id := string(pk.Connect.Username)
	// Thư viện không kiểm tra quyền của Last Will. Thiếu dòng này thì máy A có thể
	// nhờ broker báo "offline" thay cho máy B.
	if pk.Connect.WillFlag && pk.Connect.WillTopic != topicRoot+id+"/status" {
		return false
	}
	return client.ID == id && g.checkKey(id, string(pk.Connect.Password))
}

// OnACLCheck chạy mỗi khi máy gửi tin hoặc xin nghe một topic. So khớp nguyên văn,
// nên xin nghe "colmix/+/cmd" hay "colmix/#" đều bị từ chối.
func (g *gate) OnACLCheck(client *mqtt.Client, topic string, write bool) bool {
	id := string(client.Properties.Username)
	kind, own := strings.CutPrefix(topic, topicRoot+id+"/")
	if !own || !g.allowed(id) {
		return false
	}
	if write {
		return deviceSends[kind]
	}
	return kind == "cmd"
}
