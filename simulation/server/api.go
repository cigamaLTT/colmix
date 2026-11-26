package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

func newAPI(store *Store, hub *Hub, fleet *Fleet) http.Handler {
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

	// Danh sách máy. Khóa của máy chỉ hiện đúng một lần, trong mã cài đặt.
	mux.HandleFunc("GET /api/devices", func(w http.ResponseWriter, r *http.Request) {
		list, err := store.devices()
		reply(w, list, err)
	})
	mux.HandleFunc("POST /api/devices", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Name string }
		json.NewDecoder(r.Body).Decode(&body)
		id, key, err := fleet.add(body.Name)
		reply(w, map[string]string{"id": id, "setup": newSetup(id, key)}, err)
	})
	mux.HandleFunc("PATCH /api/devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Name string }
		json.NewDecoder(r.Body).Decode(&body)
		reply(w, "ok", store.renameDevice(r.PathValue("id"), body.Name))
	})
	mux.HandleFunc("POST /api/devices/{id}/key", func(w http.ResponseWriter, r *http.Request) {
		key, err := fleet.renewKey(r.PathValue("id"))
		reply(w, map[string]string{"id": r.PathValue("id"), "setup": newSetup(r.PathValue("id"), key)}, err)
	})
	mux.HandleFunc("DELETE /api/devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		reply(w, "ok", fleet.revoke(r.PathValue("id")))
	})

	// Lịch sử của một máy
	mux.HandleFunc("GET /api/devices/{id}/batches", func(w http.ResponseWriter, r *http.Request) {
		list, err := store.batches(r.PathValue("id"))
		reply(w, list, err)
	})

	// Lệnh cho một máy
	mux.HandleFunc("POST /api/devices/{id}/mix", func(w http.ResponseWriter, r *http.Request) {
		var command MixCommand
		json.NewDecoder(r.Body).Decode(&command)
		command.Action = "mix"
		command.CommandID = "w-" + newSecret()[:16] // ngẫu nhiên, nên hai máy không trùng mã mẻ
		reply(w, command, fleet.send(r.PathValue("id"), command))
	})
	mux.HandleFunc("POST /api/devices/{id}/stop", func(w http.ResponseWriter, r *http.Request) {
		reply(w, "ok", fleet.send(r.PathValue("id"), map[string]string{"action": "stop"}))
	})

	// Chỉ có trong mô phỏng: thay tay người nhấc khay (lift), đổ màu (pour), đặt lại (place).
	mux.HandleFunc("POST /api/devices/{id}/tray", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Step string }
		json.NewDecoder(r.Body).Decode(&body)
		reply(w, "ok", fleet.send(r.PathValue("id"), map[string]string{"action": "tray", "step": body.Step}))
	})

	return mux
}

// reply trả JSON, hoặc báo lỗi nếu có.
func reply(w http.ResponseWriter, data any, err error) {
	if errors.Is(err, errNoDevice) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if errors.Is(err, errOffline) {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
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
