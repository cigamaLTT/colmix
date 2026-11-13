// MQTT broker nhỏ chạy ngay trên máy này, thay cho HiveMQ khi không có mạng.
package main

import (
	"log"

	mqtt "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"
)

func main() {
	server := mqtt.New(nil)
	server.AddHook(new(auth.AllowHook), nil)
	server.AddListener(listeners.NewTCP(listeners.Config{ID: "may-ao", Address: "127.0.0.1:18883"}))
	if err := server.Serve(); err != nil {
		log.Fatal(err)
	}
	select {}
}
