package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// MixCommand là lệnh pha gửi xuống ESP32. T (xanh trời), H (hồng), V (vàng) tính bằng phần trăm.
type MixCommand struct {
	CommandID string  `json:"commandId"`
	Action    string  `json:"action"`
	Label     string  `json:"label"`
	T         float64 `json:"t"`
	H         float64 `json:"h"`
	V         float64 `json:"v"`
	TotalGram float64 `json:"totalGram"`
}

// Device đại diện cho con ESP32 ở đầu bên kia broker.
type Device struct {
	client mqtt.Client
	topic  string
	store  *Store
	hub    *Hub
}

func connectDevice(topic string, store *Store, hub *Hub) *Device {
	d := &Device{topic: topic, store: store, hub: hub}

	options := mqtt.NewClientOptions()
	options.AddBroker(env("MQTT_URL", "tcp://broker.hivemq.com:1883"))
	options.SetClientID(fmt.Sprintf("phamau-server-%x", time.Now().UnixNano()))
	options.SetUsername(os.Getenv("MQTT_USER"))
	options.SetPassword(os.Getenv("MQTT_PASS"))
	options.SetConnectRetry(true)
	options.SetOnConnectHandler(func(client mqtt.Client) {
		log.Print("đã kết nối MQTT broker")
		client.Subscribe(topic+"/status", 1, d.show(d.onStatus))
		client.Subscribe(topic+"/telemetry", 0, d.show(d.onTelemetry))
		client.Subscribe(topic+"/result", 1, d.show(d.onResult))
		client.Subscribe(topic+"/log", 0, d.show(d.onLog))
	})
	options.SetConnectionLostHandler(func(_ mqtt.Client, err error) {
		log.Print("mất kết nối MQTT: ", err)
	})

	d.client = mqtt.NewClient(options)
	d.client.Connect() // chạy ngầm, tự thử lại đến khi được
	return d
}

func (d *Device) connected() bool {
	return d.client.IsConnectionOpen()
}

// send gửi một lệnh xuống ESP32 với QoS 1.
func (d *Device) send(command any) {
	data, _ := json.Marshal(command)
	d.client.Publish(d.topic+"/cmd", 1, false, data)
	d.showLine("server → ESP32", d.topic+"/cmd", data)
}

// show cho tin hiện lên khung MQTT của dashboard rồi mới xử lý.
func (d *Device) show(next mqtt.MessageHandler) mqtt.MessageHandler {
	return func(client mqtt.Client, message mqtt.Message) {
		d.showLine("ESP32 → server", message.Topic(), message.Payload())
		next(client, message)
	}
}

func (d *Device) showLine(way, topic string, payload []byte) {
	d.hub.send("mqtt", map[string]string{
		"time": time.Now().Format("15:04:05.000"), "way": way, "topic": topic, "text": string(payload),
	})
}

// Một dòng nhật ký ESP32 in ra.
func (d *Device) onLog(_ mqtt.Client, message mqtt.Message) {
	d.hub.send("log", string(message.Payload()))
}

// ESP32 báo online / offline.
func (d *Device) onStatus(_ mqtt.Client, message mqtt.Message) {
	d.hub.send("status", string(message.Payload()))
}

// Trạng thái đang chạy: chuyển thẳng lên dashboard, không lưu.
func (d *Device) onTelemetry(_ mqtt.Client, message mqtt.Message) {
	d.hub.send("telemetry", json.RawMessage(message.Payload()))
}

// Kết quả một mẻ: lưu database rồi xác nhận để ESP32 xóa khỏi flash.
func (d *Device) onResult(_ mqtt.Client, message mqtt.Message) {
	var result Result
	if json.Unmarshal(message.Payload(), &result) != nil {
		return
	}
	if err := d.store.saveResult(result); err != nil {
		log.Print("không lưu được mẻ: ", err)
		return // không xác nhận, ESP32 sẽ gửi lại
	}
	d.send(map[string]string{"action": "ack", "commandId": result.CommandID})
	d.hub.send("result", result)
}
