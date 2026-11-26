// Server COLMIX (máy pha màu): cầu nối giữa các ESP32 (MQTT) và trang web (HTTP + WebSocket).
//
//	main.go     đọc cấu hình, nối các phần lại với nhau
//	broker.go   MQTT broker: máy nào được nối vào, dùng được topic nào
//	fleet.go    nhận tin từ các máy, gửi lệnh xuống đúng máy
//	devices.go  danh sách máy trong database
//	api.go      các địa chỉ HTTP mà trang web gọi
//	web.go      trả giao diện, cho trình duyệt giữ lại để mở nhanh
//	hub.go      đẩy dữ liệu trực tiếp lên trang web qua WebSocket
//	store.go    công thức và lịch sử trong SQLite
//	migrate.go  nâng cấp database cũ lên bản mới
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

func main() {
	store, err := openStore(env("DB", "colmix.db"), env("OLD_DB", "gouache-cmy.db"))
	if err != nil {
		log.Fatal(err)
	}

	// server them-may "Tên máy": thêm một máy rồi in mã cài đặt ra, dùng trong chay.sh
	if len(os.Args) == 3 && os.Args[1] == "them-may" {
		id, key, err := store.addDevice(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(newSetup(id, key))
		return
	}

	hub := newHub()
	fleet, err := startFleet(env("MQTT_ADDR", "localhost:1883"), store, hub)
	if err != nil {
		log.Fatal(err)
	}

	handler := newAPI(store, hub, fleet)
	if password := os.Getenv("PASSWORD"); password != "" {
		handler = requireLogin(password, handler)
	}

	addr := env("ADDR", "localhost:8080")
	log.Printf("mở http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}

// newSetup tạo "mã cài đặt": mọi thứ một máy cần để nối tới server, dán một lần vào máy.
// Có khóa của máy trong đó nên chỉ hiện đúng một lần, server không lưu lại.
func newSetup(id, key string) string {
	port, _ := strconv.Atoi(env("MQTT_PORT", "1883"))
	text, _ := json.Marshal(map[string]any{"id": id, "key": key, "host": env("MQTT_HOST", "127.0.0.1"), "port": port})
	return string(text)
}

// env đọc biến môi trường, không có thì dùng giá trị mặc định.
func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
