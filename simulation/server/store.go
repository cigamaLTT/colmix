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
	// Database có mã băm mật khẩu và khóa CA: chỉ tài khoản chạy server được đọc.
	// Tạo file trước để đặt quyền; các file -wal, -shm SQLite tạo sau sẽ theo quyền này.
	if file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600); err == nil {
		file.Chmod(0o600)
		file.Close()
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

// Filter là các điều kiện lọc lịch sử. Bỏ trống ô nào là không lọc theo ô đó.
type Filter struct {
	Device string
	User   string // tên người pha
	State  string // DONE, STOPPED, ERROR, POWER_LOSS
	From   string // ngày dạng 2026-12-25, tính cả ngày đó
	To     string
	Before string // chỉ lấy các mẻ trước mốc này, dùng cho nút "Xem thêm"
	Limit  int
}

// batches trả các mẻ mới nhất trước. Người pha chỉ thấy mẻ của các máy đang được giao, do ai pha cũng thấy.
func (s *Store) batches(user User, f Filter) ([]Result, error) {
	rows, err := s.db.Query(`
		SELECT device_id, command_id, label, state, error,
		       target_c, target_m, target_y, gram_c, gram_m, gram_y, finished_at, coalesce(users.name, '')
		FROM batches
		LEFT JOIN orders USING (device_id, command_id)
		LEFT JOIN users ON users.id = orders.user_id
		WHERE (?1 OR device_id IN (SELECT device_id FROM device_users WHERE user_id = ?2))
		  AND (?3 = '' OR device_id = ?3)
		  AND (?4 = '' OR users.name = ?4)
		  AND (?5 = '' OR state = ?5)
		  AND (?6 = '' OR finished_at >= ?6)
		  AND (?7 = '' OR finished_at <= ?7 || ' 23:59:59')
		  AND (?8 = '' OR finished_at || device_id || command_id < ?8)
		ORDER BY finished_at DESC, device_id DESC, command_id DESC LIMIT ?9`,
		user.admin(), user.ID, f.Device, f.User, f.State, f.From, f.To, f.Before, f.Limit)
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
func (s *Store) saveResult(r Result) (isNew bool, err error) {
	ended := time.Unix(r.EndedAt, 0)
	if ended.Year() < 2024 { // ESP32 chưa lấy được giờ từ Internet
		ended = time.Now()
	}
	done, err := s.db.Exec(`
		INSERT INTO batches
			(device_id, command_id, label, state, error,
			 target_c, target_m, target_y, gram_c, gram_m, gram_y, finished_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (device_id, command_id) DO NOTHING`,
		r.Device, r.CommandID, r.Label, r.State, r.Error,
		r.Target[0], r.Target[1], r.Target[2],
		r.Gram[0], r.Gram[1], r.Gram[2],
		ended.Format(timeFormat))
	if err != nil {
		return false, err
	}
	count, _ := done.RowsAffected()
	return count == 1, nil
}
