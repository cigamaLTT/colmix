package main

import (
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Hub giữ danh sách các trang web đang mở và gửi dữ liệu trực tiếp tới từng trang.
type Hub struct {
	mu      sync.Mutex
	clients map[*client]bool
	last    map[string]map[string]Event // mã máy -> status, telemetry, config mới nhất, cho trang vừa mở
	logs    map[string][]Event          // 100 dòng gần nhất của mỗi khung nhật ký, mỗi máy
}

// client là một trang web đang mở.
type client struct {
	user   User   // ai đang mở, lấy lúc nối vào. Quyền đổi thì server ngắt để trang nối lại
	device string // đang xem máy nào, rỗng là mọi máy
	conn   *websocket.Conn
	queue  chan Event // tin chờ gửi. Mỗi trang một hàng riêng, nên trang chậm không cản trang khác
}

const queueSize = 512 // đủ cho nhật ký cũ gửi lúc mở trang (tối đa khoảng 300 dòng) và vài phút tin mới

// push xếp một tin vào hàng, không bao giờ đứng chờ. Hàng đầy tức là trang quá chậm:
// ngắt, trang tự nối lại sau 2 giây và nhận trạng thái mới nhất.
func (c *client) push(e Event) {
	select {
	case c.queue <- e:
	default:
		c.conn.Close()
	}
}

// writeLoop là nơi duy nhất gửi dữ liệu cho trang này.
func (c *client) writeLoop() {
	for event := range c.queue {
		c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if c.conn.WriteJSON(event) != nil {
			c.conn.Close()
		}
	}
}

// Event là một tin gửi lên web. Type: status, telemetry, config, reply, result, alert, log (nhật ký ESP32)
// hoặc mqtt (tin MQTT).
type Event struct {
	Device string `json:"device"`
	Type   string `json:"type"`
	Data   any    `json:"data"`
}

func newHub() *Hub {
	return &Hub{
		clients: map[*client]bool{},
		last:    map[string]map[string]Event{},
		logs:    map[string][]Event{},
	}
}

// wants: người pha chỉ nhận tin của máy được giao. Trang danh sách (device rỗng) nhận tin của mọi máy
// trong quyền, trừ nhật ký vì quá nhiều.
func (c *client) wants(e Event) bool {
	if !c.user.admin() && !slices.Contains(c.user.Devices, e.Device) {
		return false
	}
	if c.device == "" {
		return e.Type != "log" && e.Type != "mqtt"
	}
	return c.device == e.Device
}

func (h *Hub) send(device, kind string, data any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	event := Event{device, kind, data}

	switch kind {
	case "status", "telemetry", "config":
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
	for client := range h.clients {
		if client.wants(event) {
			client.push(event)
		}
	}
}

// connect chạy khi một trang mở WebSocket /ws?may=may-01, và kết thúc khi tab đó đóng.
// whoIs cho biết phiên này là của ai và khi nào hết hạn.
func (h *Hub) connect(w http.ResponseWriter, r *http.Request, whoIs func() (User, time.Time, error)) {
	upgrader := websocket.Upgrader{} // mặc định từ chối trang web khác nối vào
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	// Đọc quyền trong lúc giữ khóa: kick cũng cần khóa này, nên quyền vừa bị đổi thì hoặc ở đây
	// đọc được quyền mới, hoặc kick thấy trang này mà ngắt.
	h.mu.Lock()
	user, expires, err := whoIs()
	if err != nil || user.MustChange {
		h.mu.Unlock()
		return
	}
	page := &client{user, r.URL.Query().Get("may"), conn, make(chan Event, queueSize)}
	go page.writeLoop()
	for _, events := range h.last {
		for _, event := range events {
			if page.wants(event) {
				page.push(event)
			}
		}
	}
	for _, events := range h.logs {
		for _, event := range events {
			if page.wants(event) {
				page.push(event)
			}
		}
	}
	h.clients[page] = true
	h.mu.Unlock()

	timer := time.AfterFunc(time.Until(expires), func() { conn.Close() }) // hết phiên thì ngắt
	defer timer.Stop()

	// Trang không gửi gì qua đây; đọc chỉ để biết lúc nào tab bị đóng.
	for err == nil {
		_, _, err = conn.ReadMessage()
	}

	h.mu.Lock()
	delete(h.clients, page)
	close(page.queue) // writeLoop thoát. Giữ khóa nên không ai còn xếp tin vào hàng đã đóng
	h.mu.Unlock()
}

// kick ngắt mọi trang một người đang mở. Còn quyền thì trang tự nối lại với quyền mới.
func (h *Hub) kick(user int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		if client.user.ID == user {
			client.conn.Close() // connect thấy bị ngắt thì tự dọn
		}
	}
}
