package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

const timeFormat = "2006-01-02 15:04:05"

type Recipe struct {
	ID   int64   `json:"id"`
	Name string  `json:"name"`
	C    float64 `json:"c"`    // % xanh lơ
	M    float64 `json:"m"`    // % hồng
	Y    float64 `json:"y"`    // % vàng
	Mine bool    `json:"mine"` // người đang xem có xóa được không
}

// Result là kết quả một mẻ. Mảng 3 số luôn theo thứ tự C, M, Y.
type Result struct {
	Device     string     `json:"device"` // mã máy, lấy từ topic chứ không tin nội dung tin
	CommandID  string     `json:"commandId"`
	Label      string     `json:"label"`
	State      string     `json:"state"`
	Error      string     `json:"error"`
	Gram       [3]float64 `json:"gram"`
	Target     [3]float64 `json:"target"`
	EndedAt    int64      `json:"endedAt"`    // giờ Unix do ESP32 gửi
	FinishedAt string     `json:"finishedAt"` // giờ dạng chữ, đọc từ database
	User       string     `json:"user"`       // người pha, rỗng là bấm bằng nút trên máy
}

type Store struct {
	db *sql.DB
}

// openStore mở database ở path. Chưa có file đó mà có database của bản một máy (old)
// thì chép sang rồi nâng cấp bản chép, file cũ giữ nguyên.
func openStore(path, old string) (*Store, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) && old != "" {
		if _, err := os.Stat(old); err == nil {
			if err := copyDatabase(old, path); err != nil {
				return nil, fmt.Errorf("không chép được %s: %w", old, err)
			}
			log.Printf("đã chép dữ liệu cũ từ %s", old)
		}
	}
	// WAL: đọc không phải chờ ghi. busy_timeout: file đang bận thì chờ, không báo lỗi ngay.
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite chỉ cho một nơi ghi mỗi lúc
	if err := migrate(db, path); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

// copyDatabase chép một database, kể cả khi chương trình khác đang mở nó.
func copyDatabase(from, to string) error {
	db, err := sql.Open("sqlite", "file:"+from+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`VACUUM INTO ?`, to)
	return err
}

// now là giờ hiện tại theo dạng chữ dùng trong database. Xếp theo chữ cũng đúng thứ tự thời gian.
func now() string {
	return time.Now().Format(timeFormat)
}

func (s *Store) recipes(user User) ([]Recipe, error) {
	rows, err := s.db.Query(`SELECT id, name, c, m, y, coalesce(created_by = ?, 0) OR ? FROM recipes ORDER BY id`, user.ID, user.admin())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Recipe{}
	for rows.Next() {
		var r Recipe
		if err := rows.Scan(&r.ID, &r.Name, &r.C, &r.M, &r.Y, &r.Mine); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, nil
}

var errRecipeName = errors.New("đã có màu tên này")

func (s *Store) saveRecipe(r Recipe, user int64) error {
	result, err := s.db.Exec(`INSERT INTO recipes (name, c, m, y, created_by) VALUES (?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
		r.Name, r.C, r.M, r.Y, user)
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return errRecipeName
	}
	return nil
}

// deleteRecipe: người pha chỉ xóa được màu do mình lưu, quản trị viên xóa được mọi màu.
func (s *Store) deleteRecipe(id string, user User) error {
	return changed(s.db.Exec(`DELETE FROM recipes WHERE id = ? AND (created_by = ? OR ?)`, id, user.ID, user.admin()))
}

// batches trả 50 mẻ gần nhất của một máy.
func (s *Store) batches(device string) ([]Result, error) {
	rows, err := s.db.Query(`
		SELECT device_id, command_id, label, state, error,
		       target_c, target_m, target_y, gram_c, gram_m, gram_y, finished_at, coalesce(users.name, '')
		FROM batches
		LEFT JOIN orders USING (device_id, command_id)
		LEFT JOIN users ON users.id = orders.user_id
		WHERE device_id = ? ORDER BY finished_at DESC LIMIT 50`, device)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Result{}
	for rows.Next() {
		var r Result
		err := rows.Scan(&r.Device, &r.CommandID, &r.Label, &r.State, &r.Error,
			&r.Target[0], &r.Target[1], &r.Target[2],
			&r.Gram[0], &r.Gram[1], &r.Gram[2], &r.FinishedAt, &r.User)
		if err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

// addOrder ghi lại ai gửi lệnh pha này.
func (s *Store) addOrder(device, commandID string, user int64) error {
	_, err := s.db.Exec(`INSERT INTO orders (device_id, command_id, user_id) VALUES (?, ?, ?)`, device, commandID, user)
	return err
}

// saveResult lưu một mẻ. ESP32 có thể gửi lại cùng một mẻ, nên trùng mã thì bỏ qua.
func (s *Store) saveResult(r Result) error {
	ended := time.Unix(r.EndedAt, 0)
	if ended.Year() < 2024 { // ESP32 chưa lấy được giờ từ Internet
		ended = time.Now()
	}
	_, err := s.db.Exec(`
		INSERT INTO batches
			(device_id, command_id, label, state, error,
			 target_c, target_m, target_y, gram_c, gram_m, gram_y, finished_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (device_id, command_id) DO NOTHING`,
		r.Device, r.CommandID, r.Label, r.State, r.Error,
		r.Target[0], r.Target[1], r.Target[2],
		r.Gram[0], r.Gram[1], r.Gram[2],
		ended.Format(timeFormat))
	return err
}
