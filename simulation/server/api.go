package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func newAPI(store *Store, hub *Hub, device *Link) http.Handler {
	mux := http.NewServeMux()

	// Giao diện và dữ liệu trực tiếp
	serveWeb(mux)
	mux.HandleFunc("GET /ws", hub.connect)

	// Công thức
	mux.HandleFunc("GET /api/recipes", func(w http.ResponseWriter, r *http.Request) {
		list, err := store.recipes()
		reply(w, list, err)
	})
	mux.HandleFunc("POST /api/recipes", func(w http.ResponseWriter, r *http.Request) {
		var recipe Recipe
		json.NewDecoder(r.Body).Decode(&recipe)
		reply(w, "ok", store.saveRecipe(recipe))
	})
	mux.HandleFunc("DELETE /api/recipes/{id}", func(w http.ResponseWriter, r *http.Request) {
		reply(w, "ok", store.deleteRecipe(r.PathValue("id")))
	})

	// Lịch sử
	mux.HandleFunc("GET /api/batches", func(w http.ResponseWriter, r *http.Request) {
		list, err := store.batches("may-01")
		reply(w, list, err)
	})

	// Lệnh cho máy
	sendCommand := func(w http.ResponseWriter, command any) {
		if !device.connected() {
			http.Error(w, "server chưa kết nối được MQTT broker", http.StatusServiceUnavailable)
			return
		}
		device.send(command)
		reply(w, command, nil)
	}
	mux.HandleFunc("POST /api/mix", func(w http.ResponseWriter, r *http.Request) {
		var command MixCommand
		json.NewDecoder(r.Body).Decode(&command)
		command.Action = "mix"
		command.CommandID = fmt.Sprintf("web-%x", time.Now().UnixMilli())
		sendCommand(w, command)
	})
	mux.HandleFunc("POST /api/stop", func(w http.ResponseWriter, r *http.Request) {
		sendCommand(w, map[string]string{"action": "stop"})
	})

	// Chỉ có trong mô phỏng: thay tay người nhấc khay (lift), đổ màu (pour), đặt lại (place).
	mux.HandleFunc("POST /api/tray", func(w http.ResponseWriter, r *http.Request) {
		command := map[string]string{}
		json.NewDecoder(r.Body).Decode(&command)
		command["action"] = "tray"
		sendCommand(w, command)
	})

	return mux
}

// reply trả JSON, hoặc báo lỗi nếu có.
func reply(w http.ResponseWriter, data any, err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// requireLogin bắt đăng nhập bằng tài khoản admin trước khi vào bất kỳ trang nào.
// Đăng nhập xong thì trình duyệt được phát một cookie, vì Safari không gửi mật khẩu khi mở WebSocket.
func requireLogin(password string, next http.Handler) http.Handler {
	session := rand.Text() // đổi mới mỗi lần server chạy
	same := func(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie("phien"); err == nil && same(cookie.Value, session) {
			next.ServeHTTP(w, r)
			return
		}
		user, pass, typed := r.BasicAuth()
		if user != "admin" || !same(pass, password) {
			if typed {
				time.Sleep(time.Second) // chậm lại để khó dò mật khẩu
			}
			w.Header().Set("WWW-Authenticate", `Basic realm="COLMIX"`)
			http.Error(w, "cần đăng nhập", http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "phien", Value: session, Path: "/", HttpOnly: true,
			SameSite: http.SameSiteStrictMode, Secure: r.Header.Get("X-Forwarded-Proto") == "https"})
		next.ServeHTTP(w, r)
	})
}
