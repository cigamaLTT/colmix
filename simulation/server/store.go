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
	c    REAL NOT NULL,
	m    REAL NOT NULL,
	y    REAL NOT NULL
);
CREATE TABLE IF NOT EXISTS batches (
	command_id  TEXT PRIMARY KEY,
	label       TEXT NOT NULL,
	state       TEXT NOT NULL,
	error       TEXT NOT NULL,
	target_c REAL, target_m REAL, target_y REAL,
	gram_c   REAL, gram_m   REAL, gram_y   REAL,
	finished_at TEXT NOT NULL
);`

// Chỉ thêm công thức mẫu khi bảng còn trống.
const addSampleRecipes = `
INSERT INTO recipes (name, c, m, y)
SELECT * FROM (VALUES
	('Đỏ', 0, 75, 25),
	('Cam', 0, 30, 70),
	('Vàng nghệ', 0, 10, 90),
	('Xanh cốm', 20, 0, 80),
	('Xanh lá', 60, 0, 40),
	('Lục lam', 85, 0, 15),
	('Chàm', 85, 15, 0),
	('Tím', 60, 40, 0),
	('Mận', 25, 75, 0),
	('Nâu', 40, 35, 25),
	('Rêu', 40, 8, 52),
	('Xám', 64, 24, 12))
WHERE NOT EXISTS (SELECT 1 FROM recipes);`

type Recipe struct {
	ID   int64   `json:"id"`
	Name string  `json:"name"`
	C    float64 `json:"c"` // % xanh lơ
	M    float64 `json:"m"` // % hồng
	Y    float64 `json:"y"` // % vàng
}

// Result là kết quả một mẻ. Mảng 3 số luôn theo thứ tự C, M, Y.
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
	rows, err := s.db.Query(`SELECT id, name, c, m, y FROM recipes ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Recipe{}
	for rows.Next() {
		var r Recipe
		if err := rows.Scan(&r.ID, &r.Name, &r.C, &r.M, &r.Y); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, nil
}

// saveRecipe thêm công thức mới; trùng tên thì cập nhật công thức cũ.
func (s *Store) saveRecipe(r Recipe) error {
	_, err := s.db.Exec(`
		INSERT INTO recipes (name, c, m, y) VALUES (?, ?, ?, ?)
		ON CONFLICT (name) DO UPDATE SET c = excluded.c, m = excluded.m, y = excluded.y`,
		r.Name, r.C, r.M, r.Y)
	return err
}

func (s *Store) deleteRecipe(id string) error {
	_, err := s.db.Exec(`DELETE FROM recipes WHERE id = ?`, id)
	return err
}

func (s *Store) batches() ([]Result, error) {
	rows, err := s.db.Query(`
		SELECT command_id, label, state, error,
		       target_c, target_m, target_y, gram_c, gram_m, gram_y, finished_at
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
			 target_c, target_m, target_y, gram_c, gram_m, gram_y, finished_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.CommandID, r.Label, r.State, r.Error,
		r.Target[0], r.Target[1], r.Target[2],
		r.Gram[0], r.Gram[1], r.Gram[2],
		ended.Format("2006-01-02 15:04:05"))
	return err
}
