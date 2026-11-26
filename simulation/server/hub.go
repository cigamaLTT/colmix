package main

import (
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Hub giữ danh sách các trang web đang mở và gửi dữ liệu trực tiếp tới từng trang.
type Hub struct {
	mu      sync.Mutex
	clients map[*websocket.Conn]string  // trang này đang xem máy nào, rỗng là mọi máy
	last    map[string]map[string]Event // mã máy -> status, telemetry mới nhất, cho trang vừa mở
	logs    map[string][]Event          // 100 dòng gần nhất của mỗi khung nhật ký, mỗi máy
}

// Event là một tin gửi lên web. Type: status, telemetry, reply, result, log (nhật ký ESP32)
// hoặc mqtt (tin MQTT).
type Event struct {
	Device string `json:"device"`
	Type   string `json:"type"`
	Data   any    `json:"data"`
}

func newHub() *Hub {
	return &Hub{
		clients: map[*websocket.Conn]string{},
		last:    map[string]map[string]Event{},
		logs:    map[string][]Event{},
	}
}

// wants: trang danh sách (device rỗng) nhận tin của mọi máy, trừ nhật ký vì quá nhiều.
func wants(device string, e Event) bool {
	if device == "" {
		return e.Type != "log" && e.Type != "mqtt"
	}
	return device == e.Device
}

func (h *Hub) send(device, kind string, data any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	event := Event{device, kind, data}

	switch kind {
	case "status", "telemetry":
		if h.last[device] == nil {
			h.last[device] = map[string]Event{}
		}
		h.last[device][kind] = event
		// Còn gửi được trạng thái tức là đang nối. Cần dòng này vì khi máy nối lại rất nhanh,
		// tin "offline" của kết nối cũ có thể tới sau tin "online" của kết nối mới.
		if kind == "telemetry" && h.last[device]["status"].Data != "online" {
			h.last[device]["status"] = Event{device, "status", "online"}
			h.broadcast(h.last[device]["status"])
		}
	case "log", "mqtt":
		// Nhớ riêng từng khung, để telemetry gửi liên tục không đẩy mất dòng của khung khác
		box := device + kind
		if line, ok := data.(map[string]string); ok {
			box += line["way"]
		}
		h.logs[box] = append(h.logs[box], event)
		if len(h.logs[box]) > 100 {
			h.logs[box] = h.logs[box][1:]
		}
	}
	h.broadcast(event)
}

func (h *Hub) broadcast(event Event) {
	for conn, device := range h.clients {
		if !wants(device, event) {
			continue
		}
		conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		if err := conn.WriteJSON(event); err != nil {
			conn.Close()
			delete(h.clients, conn)
		}
	}
}

// connect chạy khi một trang mở WebSocket /ws?may=may-01, và kết thúc khi tab đó đóng.
func (h *Hub) connect(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	device := r.URL.Query().Get("may")

	h.mu.Lock()
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	for _, events := range h.last {
		for _, event := range events {
			if wants(device, event) {
				conn.WriteJSON(event)
			}
		}
	}
	for _, events := range h.logs {
		for _, event := range events {
			if wants(device, event) {
				conn.WriteJSON(event)
			}
		}
	}
	h.clients[conn] = device
	h.mu.Unlock()

	// Trang không gửi gì qua đây; đọc chỉ để biết lúc nào tab bị đóng.
	for err == nil {
		_, _, err = conn.ReadMessage()
	}

	h.mu.Lock()
	delete(h.clients, conn)
	h.mu.Unlock()
}
