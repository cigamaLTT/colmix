// Server COLMIX (máy pha màu): cầu nối giữa ESP32 (MQTT) và dashboard (HTTP + WebSocket).
//
//	main.go    đọc cấu hình, nối các phần lại với nhau
//	mqtt.go    nhận trạng thái từ ESP32, gửi lệnh xuống ESP32
//	api.go     các địa chỉ HTTP mà dashboard gọi
//	web.go     trả giao diện, cho trình duyệt giữ lại để mở nhanh
//	hub.go     đẩy dữ liệu trực tiếp lên dashboard qua WebSocket
//	store.go   lưu công thức và lịch sử vào SQLite
package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	store, err := openStore(env("DB", "gouache-cmy.db"))
	if err != nil {
		log.Fatal(err)
	}
	hub := newHub()
	device := connectDevice(env("TOPIC", "phamau-k7q2x9/01"), store, hub)

	handler := newAPI(store, hub, device)
	if password := os.Getenv("PASSWORD"); password != "" {
		handler = requireLogin(password, handler)
	}

	addr := env("ADDR", "localhost:8080")
	log.Printf("mở http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}

// env đọc biến môi trường, không có thì dùng giá trị mặc định.
func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
