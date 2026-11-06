package main

import (
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Hub giữ danh sách các dashboard đang mở và gửi dữ liệu tới tất cả.
type Hub struct {
	mu      sync.Mutex
	clients map[*websocket.Conn]bool
	last    map[string]any     // status và telemetry mới nhất, cho dashboard vừa mở
	logs    map[string][]Event // 100 dòng gần nhất của mỗi khung nhật ký, cũng cho dashboard vừa mở
}

// Event là tin gửi lên dashboard. Type: status, telemetry, result, log (nhật ký ESP32) hoặc mqtt (tin MQTT).
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

func newHub() *Hub {
	return &Hub{
		clients: map[*websocket.Conn]bool{},
		last:    map[string]any{"status": "offline"},
		logs:    map[string][]Event{},
	}
}

func (h *Hub) send(kind string, data any) {
	h.mu.Lock()
	defer h.mu.Unlock()

	switch kind {
	case "status", "telemetry":
		h.last[kind] = data
	case "log", "mqtt":
		// Nhớ riêng từng khung, để telemetry gửi liên tục không đẩy mất dòng của khung khác
		box := kind
		if line, ok := data.(map[string]string); ok {
			box = line["way"]
		}
		h.logs[box] = append(h.logs[box], Event{kind, data})
		if len(h.logs[box]) > 100 {
			h.logs[box] = h.logs[box][1:]
		}
	}
	for conn := range h.clients {
		conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		if err := conn.WriteJSON(Event{kind, data}); err != nil {
			conn.Close()
			delete(h.clients, conn)
		}
	}
}

// connect chạy khi một dashboard mở WebSocket, và kết thúc khi tab đó đóng.
func (h *Hub) connect(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	h.mu.Lock()
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	for kind, data := range h.last {
		conn.WriteJSON(Event{kind, data})
	}
	for _, events := range h.logs {
		for _, event := range events {
			conn.WriteJSON(event)
		}
	}
	h.clients[conn] = true
	h.mu.Unlock()

	// Dashboard không gửi gì qua đây; đọc chỉ để biết lúc nào tab bị đóng.
	for err == nil {
		_, _, err = conn.ReadMessage()
	}

	h.mu.Lock()
	delete(h.clients, conn)
	h.mu.Unlock()
}
