// Server COLMIX (máy pha màu): cầu nối giữa các ESP32 (MQTT) và trang web (HTTP + WebSocket).
//
//	main.go     đọc cấu hình, nối các phần lại với nhau
//	broker.go   MQTT broker: máy nào được nối vào, dùng được topic nào
//	fleet.go    nhận tin từ các máy, gửi lệnh xuống đúng máy
//	alerts.go   cảnh báo: sắp hết màu, cảm biến hỏng, mất liên lạc, mẻ lỗi
//	tls.go      mã hóa đường MQTT, tạo mã cài đặt cho máy
//	devices.go  danh sách máy trong database
//	users.go    người dùng, phiên đăng nhập, quyền dùng máy, nhật ký quản trị
//	auth.go     đăng nhập, kiểm tra quyền trước mỗi yêu cầu
//	api.go      các địa chỉ HTTP mà trang web gọi
//	web.go      trả giao diện, cho trình duyệt giữ lại để mở nhanh
//	hub.go      đẩy dữ liệu trực tiếp lên trang web qua WebSocket
//	store.go    công thức và lịch sử trong SQLite
//	backup.go   sao lưu database mỗi ngày
//	migrate.go  nâng cấp database cũ lên bản mới
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	database := env("DB", "colmix.db")
	store, err := openStore(database, env("OLD_DB", "gouache-cmy.db"))
	if err != nil {
		log.Fatal(err)
	}

	// server them-may "Tên máy": thêm một máy rồi in mã cài đặt ra, dùng trong chay.sh
	if len(os.Args) == 3 && os.Args[1] == "them-may" {
		id, key, err := store.addDevice(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		setup, err := store.setupCode(id, key)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(setup)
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
	fleet, err := startFleet(env("MQTT_ADDR", defaultMQTT), store, hub)
	if err != nil {
		log.Fatal(err)
	}

	go fleet.watch()
	go store.backupDaily(env("BACKUP_DIR", filepath.Join(filepath.Dir(database), "sao-luu")))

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

// env đọc biến môi trường, không có thì dùng giá trị mặc định.
func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
