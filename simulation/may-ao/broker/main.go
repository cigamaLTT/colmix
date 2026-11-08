// MQTT broker nhỏ chạy ngay trên máy này, thay cho HiveMQ khi không có mạng.
// Phải có tài khoản mới kết nối được, và mỗi tài khoản chỉ dùng được đúng topic của nó.
package main

import (
	"log"
	"os"

	mqtt "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"
)

func main() {
	server := mqtt.New(nil)
	topic := os.Getenv("TOPIC")
	server.AddHook(new(auth.Hook), &auth.Options{Ledger: &auth.Ledger{
		Auth: auth.AuthRules{
			{Username: "esp32", Password: auth.RString(os.Getenv("ESP32_PASS")), Allow: true},
			{Username: "server", Password: auth.RString(os.Getenv("SERVER_PASS")), Allow: true},
		},
		ACL: auth.ACLRules{
			// ESP32 chỉ được nhận lệnh, không tự gửi lệnh được. Server thì ngược lại.
			{Username: "esp32", Filters: auth.Filters{
				auth.RString(topic + "/cmd"):       auth.ReadOnly,
				auth.RString(topic + "/telemetry"): auth.WriteOnly,
				auth.RString(topic + "/result"):    auth.WriteOnly,
				auth.RString(topic + "/status"):    auth.WriteOnly,
				auth.RString(topic + "/log"):       auth.WriteOnly,
			}},
			{Username: "server", Filters: auth.Filters{
				auth.RString(topic + "/cmd"):       auth.WriteOnly,
				auth.RString(topic + "/telemetry"): auth.ReadOnly,
				auth.RString(topic + "/result"):    auth.ReadOnly,
				auth.RString(topic + "/status"):    auth.ReadOnly,
				auth.RString(topic + "/log"):       auth.ReadOnly,
			}},
		},
	}})
	server.AddListener(listeners.NewTCP(listeners.Config{ID: "may-ao", Address: "127.0.0.1:18883"}))
	if err := server.Serve(); err != nil {
		log.Fatal(err)
	}
	select {}
}
