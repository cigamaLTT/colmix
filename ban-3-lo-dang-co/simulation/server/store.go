package main

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

const createTables = `
CREATE TABLE IF NOT EXISTS recipes (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL UNIQUE,
	t    REAL NOT NULL,
	d    REAL NOT NULL,
	l    REAL NOT NULL
);
CREATE TABLE IF NOT EXISTS batches (
	command_id  TEXT PRIMARY KEY,
	label       TEXT NOT NULL,
	state       TEXT NOT NULL,
	error       TEXT NOT NULL,
	target_t REAL, target_d REAL, target_l REAL,
	gram_t   REAL, gram_d   REAL, gram_l   REAL,
	finished_at TEXT NOT NULL
);`

// Chỉ thêm công thức mẫu khi bảng còn trống.
const addSampleRecipes = `
INSERT INTO recipes (name, t, d, l)
SELECT * FROM (VALUES
	('Xanh ngọc', 35, 30, 35),
	('Lục bảo', 50, 0, 50),
	('Xanh cổ vịt', 80, 0, 20),
	('Xanh khói', 70, 30, 0),
	('Xám xanh', 40, 60, 0),
	('Be', 15, 85, 0),
	('Xanh lá', 0, 30, 70),
	('Xanh cốm', 0, 60, 40),
	('Xanh trà', 20, 60, 20),
	('Rêu nhạt', 10, 80, 10),
	('Vàng rơm', 0, 85, 15),
	('Kem', 0, 92, 8))
WHERE NOT EXISTS (SELECT 1 FROM recipes);`

type Recipe struct {
	ID   int64   `json:"id"`
	Name string  `json:"name"`
	T    float64 `json:"t"` // % xanh trời
	D    float64 `json:"d"` // % màu da
	L    float64 `json:"l"` // % xanh lá cây
}

// Result là kết quả một mẻ. Mảng 3 số luôn theo thứ tự T, D, L.
type Result struct {
	CommandID  string     `json:"commandId"`
	Label      string     `json:"label"`
	State      string     `json:"state"`
	Error      string     `json:"error"`
	Gram       [3]float64 `json:"gram"`
	Target     [3]float64 `json:"target"`
	EndedAt    int64      `json:"endedAt"`    // giờ Unix do ESP32 gửi
	FinishedAt string     `json:"finishedAt"` // giờ dạng chữ, đọc từ database
}

type Store struct {
	db *sql.DB
}

func openStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite chỉ cho một nơi ghi mỗi lúc
	if _, err := db.Exec(createTables + addSampleRecipes); err != nil {
		return nil, err
	}
	return &Store{db}, nil
}

func (s *Store) recipes() ([]Recipe, error) {
	rows, err := s.db.Query(`SELECT id, name, t, d, l FROM recipes ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Recipe{}
	for rows.Next() {
		var r Recipe
		if err := rows.Scan(&r.ID, &r.Name, &r.T, &r.D, &r.L); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, nil
}

// saveRecipe thêm công thức mới; trùng tên thì cập nhật công thức cũ.
func (s *Store) saveRecipe(r Recipe) error {
	_, err := s.db.Exec(`
		INSERT INTO recipes (name, t, d, l) VALUES (?, ?, ?, ?)
		ON CONFLICT (name) DO UPDATE SET t = excluded.t, d = excluded.d, l = excluded.l`,
		r.Name, r.T, r.D, r.L)
	return err
}

func (s *Store) deleteRecipe(id string) error {
	_, err := s.db.Exec(`DELETE FROM recipes WHERE id = ?`, id)
	return err
}

func (s *Store) batches() ([]Result, error) {
	rows, err := s.db.Query(`
		SELECT command_id, label, state, error,
		       target_t, target_d, target_l, gram_t, gram_d, gram_l, finished_at
		FROM batches ORDER BY finished_at DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Result{}
	for rows.Next() {
		var r Result
		err := rows.Scan(&r.CommandID, &r.Label, &r.State, &r.Error,
			&r.Target[0], &r.Target[1], &r.Target[2],
			&r.Gram[0], &r.Gram[1], &r.Gram[2], &r.FinishedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, nil
}

// saveResult lưu một mẻ. ESP32 có thể gửi lại cùng một mẻ, nên trùng mã thì bỏ qua.
func (s *Store) saveResult(r Result) error {
	ended := time.Unix(r.EndedAt, 0)
	if ended.Year() < 2024 { // ESP32 chưa lấy được giờ từ Internet
		ended = time.Now()
	}
	_, err := s.db.Exec(`
		INSERT OR IGNORE INTO batches
			(command_id, label, state, error,
			 target_t, target_d, target_l, gram_t, gram_d, gram_l, finished_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.CommandID, r.Label, r.State, r.Error,
		r.Target[0], r.Target[1], r.Target[2],
		r.Gram[0], r.Gram[1], r.Gram[2],
		ended.Format("2006-01-02 15:04:05"))
	return err
}
