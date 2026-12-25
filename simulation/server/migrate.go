package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
)

// Các bước nâng cấp database, chạy lần lượt từ trên xuống. SQLite giữ sẵn một số "user_version"
// trong file: số đó là bao nhiêu thì đã chạy bấy nhiêu bước.
// Đã phát hành thì KHÔNG sửa bước cũ, chỉ thêm bước mới vào cuối.
var migrations = []string{
	// 1. Bản một máy. Database cũ đã có hai bảng này thì giữ nguyên.
	`CREATE TABLE IF NOT EXISTS recipes (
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
	);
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
	WHERE NOT EXISTS (SELECT 1 FROM recipes);`,

	// 2. Nhiều máy. Mẻ cũ không ghi máy nào pha, nên gán hết cho may-01.
	// Khóa chính là cặp (máy, mã mẻ): hai máy lỡ trùng mã mẻ vẫn không đè lên nhau.
	`CREATE TABLE devices (
		id         TEXT PRIMARY KEY,
		name       TEXT NOT NULL,
		key_hash   TEXT NOT NULL,
		created_at TEXT NOT NULL,
		revoked_at TEXT
	);
	INSERT INTO devices SELECT 'may-01', 'Máy 1', '', datetime('now', 'localtime'), NULL
	WHERE EXISTS (SELECT 1 FROM batches);

	ALTER TABLE batches RENAME TO batches_old;
	CREATE TABLE batches (
		device_id   TEXT NOT NULL REFERENCES devices (id),
		command_id  TEXT NOT NULL,
		label       TEXT NOT NULL,
		state       TEXT NOT NULL,
		error       TEXT NOT NULL,
		target_c REAL, target_m REAL, target_y REAL,
		gram_c   REAL, gram_m   REAL, gram_y   REAL,
		finished_at TEXT NOT NULL,
		PRIMARY KEY (device_id, command_id)
	);
	INSERT INTO batches
		SELECT 'may-01', command_id, label, state, error,
		       target_c, target_m, target_y, gram_c, gram_m, gram_y, finished_at FROM batches_old;
	DROP TABLE batches_old;
	CREATE INDEX batches_time ON batches (finished_at);`,

	// 3. Người dùng, phiên đăng nhập, ai được dùng máy nào, nhật ký quản trị.
	`CREATE TABLE users (
		id            INTEGER PRIMARY KEY,
		name          TEXT NOT NULL UNIQUE COLLATE NOCASE,
		password_hash TEXT NOT NULL,
		role          TEXT NOT NULL CHECK (role IN ('admin', 'operator')),
		must_change   INTEGER NOT NULL DEFAULT 0, -- phải đổi mật khẩu rồi mới được làm việc khác
		disabled      INTEGER NOT NULL DEFAULT 0, -- khóa chứ không xóa, vì lịch sử còn nhắc tới
		created_at    TEXT NOT NULL
	);
	CREATE TABLE sessions (
		token_hash TEXT PRIMARY KEY,
		user_id    INTEGER NOT NULL REFERENCES users (id),
		expires_at INTEGER NOT NULL
	);
	CREATE TABLE device_users (
		device_id TEXT NOT NULL REFERENCES devices (id),
		user_id   INTEGER NOT NULL REFERENCES users (id),
		PRIMARY KEY (device_id, user_id)
	);
	CREATE TABLE audit (
		id     INTEGER PRIMARY KEY,
		at     TEXT NOT NULL,
		user   TEXT NOT NULL,
		action TEXT NOT NULL,
		detail TEXT NOT NULL
	);
	-- Ai đã gửi lệnh pha nào. Ghi lúc gửi lệnh, tới khi có kết quả thì tra ra người pha.
	-- Mẻ bấm bằng nút trên máy không có dòng nào ở đây.
	CREATE TABLE orders (
		device_id  TEXT NOT NULL,
		command_id TEXT NOT NULL,
		user_id    INTEGER NOT NULL REFERENCES users (id),
		PRIMARY KEY (device_id, command_id)
	);
	ALTER TABLE recipes ADD COLUMN created_by INTEGER REFERENCES users (id);`,

	// 4. Cảnh báo. ended_at NULL là chuyện còn đang xảy ra; mỗi máy chỉ có một dòng như vậy cho mỗi loại.
	`CREATE TABLE alerts (
		id         INTEGER PRIMARY KEY,
		device_id  TEXT NOT NULL REFERENCES devices (id),
		kind       TEXT NOT NULL,
		detail     TEXT NOT NULL,
		started_at TEXT NOT NULL,
		ended_at   TEXT
	);
	CREATE UNIQUE INDEX alerts_open ON alerts (device_id, kind) WHERE ended_at IS NULL;
	ALTER TABLE devices ADD COLUMN last_seen INTEGER NOT NULL DEFAULT 0; -- giờ Unix, 0 là chưa nối lần nào`,

	// 5. Nơi cấp chứng chỉ TLS riêng của server này, đúng một dòng (xem tls.go).
	`CREATE TABLE authority (cert BLOB NOT NULL, key BLOB NOT NULL);`,
}

// migrate đưa database lên bản mới nhất. Mỗi bước là một transaction: lỗi giữa chừng thì
// database vẫn y như trước bước đó.
func migrate(db *sql.DB, path string) error {
	var version, tables int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	if version > len(migrations) {
		return fmt.Errorf("database ở bản %d, mới hơn chương trình này (bản %d)", version, len(migrations))
	}
	if version == len(migrations) {
		return nil
	}

	// Có dữ liệu cũ thì chép ra một bản trước khi sửa
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table'`).Scan(&tables); err != nil {
		return err
	}
	if tables > 0 {
		backup := fmt.Sprintf("%s.truoc-ban-%d", path, len(migrations))
		os.Remove(backup)
		if _, err := db.Exec(`VACUUM INTO ?`, backup); err != nil {
			return fmt.Errorf("không sao lưu được trước khi nâng cấp: %w", err)
		}
		log.Printf("đã sao lưu database cũ vào %s", backup)
	}

	for ; version < len(migrations); version++ {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[version] + fmt.Sprintf("\nPRAGMA user_version = %d;", version+1)); err != nil {
			tx.Rollback()
			return fmt.Errorf("nâng cấp database lên bản %d: %w", version+1, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
