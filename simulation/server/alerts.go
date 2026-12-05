package main

import (
	"encoding/json"
	"log"
	"time"
)

// Alert là một chuyện cần người để ý ở một máy. EndedAt rỗng là còn đang xảy ra.
// Chữ hiện cho người đọc nằm ở giao diện (web/src/chu.ts), ở đây chỉ có loại và chi tiết.
type Alert struct {
	ID        int64  `json:"id"`
	Device    string `json:"device"`
	Kind      string `json:"kind"`
	Detail    string `json:"detail"`
	StartedAt string `json:"startedAt"`
	EndedAt   string `json:"endedAt"`
}

const (
	alertOffline = "offline" // mất liên lạc
	alertBatch   = "batch"   // mẻ gần nhất bị lỗi, Detail là mã lỗi
)

var (
	alertLow    = [3]string{"low-c", "low-m", "low-y"}          // sắp hết màu
	alertSensor = [3]string{"sensor-c", "sensor-m", "sensor-y"} // cảm biến mức hỏng
)

const (
	checkEvery   = 10 * time.Second
	offlineAfter = 90 * time.Second // mất mạng thoáng qua thì không báo
	lowGram      = 150              // còn 150 g: trừ 50 g luôn chừa lại thì chỉ đủ một mẻ 100 g
	refilledGram = 200              // phải lên hẳn mức này mới thôi báo, để số đo dao động không làm báo đi báo lại
)

// watch xem lại mọi máy theo chu kỳ, chạy suốt đời server.
func (f *Fleet) watch() {
	started := time.Now()
	for now := range time.Tick(checkEvery) {
		// Server vừa bật thì các máy chưa kịp nối lại, đừng vội báo mất liên lạc
		f.checkAlerts(now, now.Sub(started) > offlineAfter)
	}
}

// checkAlerts so tình trạng từng máy với các cảnh báo đang mở: có chuyện mới thì mở, hết chuyện thì đóng.
func (f *Fleet) checkAlerts(now time.Time, checkOffline bool) {
	devices, err := f.store.devices()
	if err != nil {
		log.Print("cảnh báo: ", err)
		return
	}
	for _, d := range devices {
		if d.RevokedAt != "" {
			continue
		}
		if !f.broker.connected(d.ID) {
			// Máy chưa nối lần nào là máy chưa lắp xong, không phải mất liên lạc
			if checkOffline && d.LastSeen > 0 && now.Unix()-d.LastSeen > int64(offlineAfter.Seconds()) {
				f.startAlert(d.ID, alertOffline, "")
			}
			continue // không biết mức màu hiện tại, giữ nguyên các cảnh báo khác
		}
		f.store.db.Exec(`UPDATE devices SET last_seen = ? WHERE id = ?`, now.Unix(), d.ID)
		f.endAlert(d.ID, alertOffline)
		f.checkLevels(d.ID)
	}
}

// checkLevels xem mức ba màu máy vừa báo lên.
func (f *Fleet) checkLevels(id string) {
	var status struct{ Level []int }
	var config struct{ GramPerPercent []float64 }
	if !f.hub.latest(id, "telemetry", &status) || !f.hub.latest(id, "config", &config) ||
		len(status.Level) != 3 || len(config.GramPerPercent) != 3 {
		return
	}
	for i, level := range status.Level {
		if level < 0 {
			f.startAlert(id, alertSensor[i], "")
			continue // không đo được thì không biết còn hay hết
		}
		f.endAlert(id, alertSensor[i])
		gram := float64(level) * config.GramPerPercent[i]
		if gram < lowGram {
			f.startAlert(id, alertLow[i], "")
		} else if gram >= refilledGram {
			f.endAlert(id, alertLow[i])
		}
	}
}

// alertBatch: mẻ lỗi hay mất điện thì báo, mẻ sau pha xong thì thôi. Người dùng tự bấm Dừng không phải là lỗi.
func (f *Fleet) alertBatch(r Result) {
	switch r.State {
	case "ERROR":
		f.startAlert(r.Device, alertBatch, r.Error)
	case "POWER_LOSS":
		f.startAlert(r.Device, alertBatch, r.State)
	case "DONE":
		f.endAlert(r.Device, alertBatch)
	}
}

// startAlert mở một cảnh báo. Đang mở sẵn với cùng chi tiết thì thôi.
func (f *Fleet) startAlert(id, kind, detail string) {
	f.tellAlert(id, f.store.change(`
		INSERT INTO alerts (device_id, kind, detail, started_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (device_id, kind) WHERE ended_at IS NULL
		DO UPDATE SET detail = excluded.detail, started_at = excluded.started_at WHERE detail != excluded.detail`,
		id, kind, detail, now()))
}

func (f *Fleet) endAlert(id, kind string) {
	f.tellAlert(id, f.store.change(
		`UPDATE alerts SET ended_at = ? WHERE device_id = ? AND kind = ? AND ended_at IS NULL`, now(), id, kind))
}

// tellAlert báo cho các trang web đang mở biết để tải lại danh sách cảnh báo.
func (f *Fleet) tellAlert(id string, changed bool) {
	if changed {
		f.hub.send(id, "alert", nil)
	}
}

// change chạy một câu lệnh ghi, trả về true nếu có dòng nào đổi.
func (s *Store) change(query string, args ...any) bool {
	result, err := s.db.Exec(query, args...)
	if err != nil {
		log.Print("cảnh báo: ", err)
		return false
	}
	count, _ := result.RowsAffected()
	return count > 0
}

// alerts trả các cảnh báo của những máy người này được dùng: đang mở trước, rồi 50 cái cũ gần nhất.
func (s *Store) alerts(user User) ([]Alert, error) {
	rows, err := s.db.Query(`
		SELECT id, device_id, kind, detail, started_at, coalesce(ended_at, '') FROM alerts
		WHERE ?1 OR device_id IN (SELECT device_id FROM device_users WHERE user_id = ?2)
		ORDER BY ended_at IS NOT NULL, coalesce(ended_at, started_at) DESC, id DESC
		LIMIT 50 + (SELECT count(*) FROM alerts WHERE ended_at IS NULL)`, user.admin(), user.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Alert{}
	for rows.Next() {
		var a Alert
		if err := rows.Scan(&a.ID, &a.Device, &a.Kind, &a.Detail, &a.StartedAt, &a.EndedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

// latest đọc tin mới nhất thuộc loại này của một máy. Chưa có thì trả về false.
func (h *Hub) latest(device, kind string, out any) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	data, ok := h.last[device][kind].Data.(json.RawMessage)
	return ok && json.Unmarshal(data, out) == nil
}
