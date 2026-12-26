package main

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"sync"
	"time"
)

// MixCommand là lệnh pha gửi xuống ESP32. C (xanh lơ), M (hồng), Y (vàng) tính bằng phần trăm.
type MixCommand struct {
	CommandID string  `json:"commandId"`
	Action    string  `json:"action"`
	Label     string  `json:"label"`
	C         float64 `json:"c"`
	M         float64 `json:"m"`
	Y         float64 `json:"y"`
	TotalGram float64 `json:"totalGram"`
}

// CalibrateCommand là một bước hiệu chuẩn: zero, weight, tray, bottle, pump (xem calibrate() trong sketch.ino),
// hoặc stir để đổi thời gian khuấy.
type CalibrateCommand struct {
	CommandID string  `json:"commandId"`
	Action    string  `json:"action"`
	Step      string  `json:"step"`
	Color     int     `json:"color"` // 0, 1, 2 là C, M, Y; dùng cho bottle và pump
	Gram      float64 `json:"gram"`  // dùng cho weight và bottle
	Seconds   int     `json:"seconds"`
}

// MotorCommand quay thử một động cơ vài giây, để kiểm tra dây lúc lắp máy.
type MotorCommand struct {
	CommandID string  `json:"commandId"`
	Action    string  `json:"action"`
	Motor     int     `json:"motor"` // 1, 2, 3 là bơm C, M, Y; 4 là khuấy
	Seconds   float64 `json:"seconds"`
}

var errOffline = errors.New("máy đang ngoại tuyến")

// Fleet là toàn bộ các máy pha màu: ai được nối vào, nhận tin gì thì làm gì, gửi lệnh cho máy nào.
type Fleet struct {
	store  *Store
	hub    *Hub
	broker *Broker

	mu     sync.RWMutex
	hashes map[string]string // mã máy -> mã băm của khóa. Chỉ có các máy đang được dùng
}

func startFleet(address string, store *Store, hub *Hub) (*Fleet, error) {
	f := &Fleet{store: store, hub: hub, hashes: map[string]string{}}
	devices, err := store.devices()
	if err != nil {
		return nil, err
	}
	for _, d := range devices {
		if d.keyHash != "" {
			f.hashes[d.ID] = d.keyHash
		}
	}
	tlsConfig, err := store.serverTLS(mqttHost())
	if err != nil {
		return nil, err
	}
	f.broker, err = startBroker(address, tlsConfig, f.checkKey, f.allowed, f.receive)
	return f, err
}

func (f *Fleet) checkKey(id, key string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	hash, ok := f.hashes[id]
	return ok && subtle.ConstantTimeCompare([]byte(hash), []byte(hashSecret(key))) == 1
}

func (f *Fleet) allowed(id string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	_, ok := f.hashes[id]
	return ok
}

// ---------- Thêm, đổi khóa, thu hồi máy ----------

func (f *Fleet) add(name string) (id, key string, err error) {
	id, key, err = f.store.addDevice(name)
	if err == nil {
		f.setKey(id, key)
	}
	return id, key, err
}

// renewKey cấp khóa mới và ngắt kết nối đang dùng khóa cũ.
func (f *Fleet) renewKey(id string) (string, error) {
	key, err := f.store.newDeviceKey(id)
	if err == nil {
		f.setKey(id, key)
		f.broker.disconnect(id)
	}
	return key, err
}

func (f *Fleet) setKey(id, key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hashes[id] = hashSecret(key)
}

// revoke thu hồi máy: xóa khóa trước rồi mới ngắt, nên máy không kịp nối lại.
func (f *Fleet) revoke(id string) error {
	if err := f.store.revokeDevice(id); err != nil {
		return err
	}
	f.mu.Lock()
	delete(f.hashes, id)
	f.mu.Unlock()
	f.broker.disconnect(id)
	f.hub.send(id, "status", "offline")
	return nil
}

// ---------- Tin từ server xuống máy ----------

// send gửi một lệnh xuống máy. Máy ngoại tuyến thì báo lỗi chứ không để dành,
// vì lúc có mạng lại có thể không ai đứng cạnh máy.
func (f *Fleet) send(id string, command any) error {
	if !f.broker.connected(id) {
		return errOffline
	}
	data, err := json.Marshal(command)
	if err != nil {
		return err
	}
	f.showLine(id, "server → ESP32", "cmd", data)
	return f.broker.send(id, data)
}

// ---------- Tin từ máy lên server ----------

// receive xử lý mọi tin máy gửi lên. Mã máy lấy từ topic, mà broker chỉ cho máy gửi vào topic của
// chính nó, nên tin được là đúng máy.
func (f *Fleet) receive(id, kind string, payload []byte) {
	if kind != "log" {
		f.showLine(id, "ESP32 → server", kind, payload)
	}
	switch kind {
	case "status":
		f.hub.send(id, "status", string(payload))
	case "log":
		f.hub.send(id, "log", string(payload))
	case "telemetry", "reply", "config": // chuyển thẳng lên dashboard, không lưu
		if json.Valid(payload) {
			f.hub.send(id, kind, json.RawMessage(payload))
		}
	case "result":
		f.onResult(id, payload)
	}
}

// onResult lưu kết quả một mẻ rồi mới xác nhận, để ESP32 xóa khỏi flash.
func (f *Fleet) onResult(id string, payload []byte) {
	var result Result
	if json.Unmarshal(payload, &result) != nil || result.CommandID == "" {
		return
	}
	result.Device = id
	isNew, err := f.store.saveResult(result)
	if err != nil {
		log.Printf("%s: không lưu được mẻ: %v", id, err)
		return // không xác nhận, ESP32 sẽ gửi lại
	}
	f.send(id, map[string]string{"action": "ack", "commandId": result.CommandID})
	f.hub.send(id, "result", result)
	if isNew { // máy gửi trùng thì không báo lại lần nữa
		f.alertBatch(result)
	}
}

// showLine cho một tin hiện lên khung MQTT của dashboard.
func (f *Fleet) showLine(id, way, kind string, payload []byte) {
	f.hub.send(id, "mqtt", map[string]string{
		"time": time.Now().Format("15:04:05.000"), "way": way, "topic": topicRoot + id + "/" + kind, "text": string(payload),
	})
}
