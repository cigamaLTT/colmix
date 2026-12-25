// Server COLMIX (máy pha màu): cầu nối giữa các ESP32 (MQTT) và trang web (HTTP + WebSocket).
//
//	main.go     đọc cấu hình, nối các phần lại với nhau
//	broker.go   MQTT broker: máy nào được nối vào, dùng được topic nào
//	fleet.go    nhận tin từ các máy, gửi lệnh xuống đúng máy
//	alerts.go   cảnh báo: sắp hết màu, cảm biến hỏng, mất liên lạc, mẻ lỗi
//	devices.go  danh sách máy trong database
//	users.go    người dùng, phiên đăng nhập, quyền dùng máy, nhật ký quản trị
//	auth.go     đăng nhập, kiểm tra quyền trước mỗi yêu cầu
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
	"time"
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

	// server mat-khau admin: đặt lại mật khẩu khi quên
	if len(os.Args) == 3 && os.Args[1] == "mat-khau" {
		if err := resetPassword(store, os.Args[2]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := firstAdmin(store); err != nil {
		log.Fatal(err)
	}

	hub := newHub()
	fleet, err := startFleet(env("MQTT_ADDR", "localhost:1883"), store, hub)
	if err != nil {
		log.Fatal(err)
	}

	go fleet.watch()

	addr := env("ADDR", "localhost:8080")
	log.Printf("mở http://%s", addr)
	server := &http.Server{Addr: addr, Handler: newAPI(store, hub, fleet), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

// firstAdmin tạo tài khoản admin khi database chưa có ai. Mật khẩu ngẫu nhiên, chỉ in ra màn hình này,
// và phải đổi ngay lần đăng nhập đầu.
func firstAdmin(store *Store) error {
	users, err := store.users()
	if err != nil || len(users) > 0 {
		return err
	}
	password := env("ADMIN_PASSWORD", newSecret()[:12])
	if _, err := store.addUser("admin", password, "admin"); err != nil {
		return err
	}
	fmt.Printf("\n  Tài khoản đầu tiên: admin / %s   (đăng nhập xong phải đổi mật khẩu)\n\n", password)
	return nil
}

// resetPassword đặt lại mật khẩu cho người đã quên, chạy trên chính máy đặt server.
func resetPassword(store *Store, name string) error {
	users, err := store.users()
	if err != nil {
		return err
	}
	for _, user := range users {
		if user.Name == name {
			password := newSecret()[:12]
			fmt.Printf("Mật khẩu mới của %s: %s (đăng nhập xong phải đổi)\n", name, password)
			return store.setPassword(user.ID, password, true)
		}
	}
	return errNotFound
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
