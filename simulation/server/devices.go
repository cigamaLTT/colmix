package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
)

// Device là một máy pha màu. Mã máy (may-01, may-02...) cũng là tên tài khoản MQTT của nó.
type Device struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
	RevokedAt string `json:"revokedAt"` // rỗng là đang được dùng
	LastSeen  int64  `json:"lastSeen"`  // giờ Unix lần cuối còn nối, 0 là chưa nối lần nào
	keyHash   string
}

var (
	errNotFound   = errors.New("không tìm thấy")
	errDeviceName = errors.New("tên máy phải từ 1 đến 40 ký tự")
)

// hashSecret băm khóa của máy trước khi lưu, để lộ database cũng không lộ khóa.
// Khóa là 32 ký tự ngẫu nhiên nên SHA-256 là đủ; mật khẩu do người đặt thì phải dùng bcrypt.
func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func newSecret() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func (s *Store) devices() ([]Device, error) {
	rows, err := s.db.Query(`SELECT id, name, key_hash, created_at, coalesce(revoked_at, ''), last_seen FROM devices ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Device{}
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.ID, &d.Name, &d.keyHash, &d.CreatedAt, &d.RevokedAt, &d.LastSeen); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

// addDevice tạo máy mới, trả về mã và khóa. Máy bị thu hồi vẫn còn dòng trong bảng, nên mã không bị dùng lại.
func (s *Store) addDevice(name string) (id, key string, err error) {
	if name = strings.TrimSpace(name); name == "" || len([]rune(name)) > 40 {
		return "", "", errDeviceName
	}
	key = newSecret()
	err = s.db.QueryRow(`
		INSERT INTO devices (id, name, key_hash, created_at)
		SELECT printf('may-%02d', coalesce(max(CAST(substr(id, 5) AS INTEGER)), 0) + 1), ?, ?, ? FROM devices
		RETURNING id`, name, hashSecret(key), now()).Scan(&id)
	return id, key, err
}

// newDeviceKey cấp khóa mới: khóa cũ hết dùng được, máy đang bị thu hồi thì dùng lại được.
func (s *Store) newDeviceKey(id string) (key string, err error) {
	key = newSecret()
	return key, changed(s.db.Exec(`UPDATE devices SET key_hash = ?, revoked_at = NULL WHERE id = ?`, hashSecret(key), id))
}

func (s *Store) renameDevice(id, name string) error {
	if name = strings.TrimSpace(name); name == "" || len([]rune(name)) > 40 {
		return errDeviceName
	}
	return changed(s.db.Exec(`UPDATE devices SET name = ? WHERE id = ?`, name, id))
}

func (s *Store) revokeDevice(id string) error {
	s.change(`UPDATE alerts SET ended_at = ? WHERE device_id = ? AND ended_at IS NULL`, now(), id) // không còn dùng thì không cần báo
	return changed(s.db.Exec(`UPDATE devices SET key_hash = '', revoked_at = ? WHERE id = ?`, now(), id))
}

// changed báo lỗi nếu câu lệnh không sửa dòng nào.
func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return errNotFound
	}
	return nil
}
