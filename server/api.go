package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"time"
)

//go:embed web
var webFiles embed.FS

func newAPI(store *Store, hub *Hub, device *Device) http.Handler {
	mux := http.NewServeMux()

	// Giao diện và dữ liệu trực tiếp
	web, _ := fs.Sub(webFiles, "web")
	mux.Handle("GET /", http.FileServerFS(web))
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
		list, err := store.batches()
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
func requireLogin(password string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ := r.BasicAuth()
		if user != "admin" || pass != password {
			w.Header().Set("WWW-Authenticate", `Basic realm="May pha mau"`)
			http.Error(w, "cần đăng nhập", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
