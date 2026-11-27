package main

import (
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// User là một tài khoản. Role: "admin" quản lý máy và người dùng, "operator" chỉ dùng máy được giao.
type User struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	Role       string   `json:"role"`
	MustChange bool     `json:"mustChange"`
	Disabled   bool     `json:"disabled"`
	Devices    []string `json:"devices"` // các máy được giao; quản trị viên thì dùng được mọi máy
}

func (u User) admin() bool { return u.Role == "admin" }

const sessionTime = 7 * 24 * time.Hour

var (
	errPassword   = errors.New("mật khẩu phải từ 8 đến 72 ký tự")
	errUserName   = errors.New("tên đăng nhập phải từ 1 đến 32 ký tự")
	errUserTaken  = errors.New("đã có tên đăng nhập này")
	errRole       = errors.New("vai trò phải là admin hoặc operator")
	errLastAdmin  = errors.New("phải còn ít nhất một quản trị viên dùng được")
	errWrongLogin = errors.New("sai tên đăng nhập hoặc mật khẩu")
)

var passwordCost = bcrypt.DefaultCost // test hạ xuống cho nhanh

// hashPassword dùng bcrypt: cố tình chậm (khoảng 1/20 giây) để lộ database cũng khó dò ra mật khẩu.
func hashPassword(password string) (string, error) {
	if len(password) < 8 || len(password) > 72 { // bcrypt chỉ nhận tối đa 72 byte
		return "", errPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
	return string(hash), err
}

// Tên không tồn tại vẫn so với mã băm này, để thời gian trả lời không để lộ tên nào có thật.
var nobodyHash, _ = hashPassword("khong ai dung mat khau nay")

func (s *Store) checkPassword(name, password string) (User, error) {
	var id int64
	hash := nobodyHash
	s.db.QueryRow(`SELECT id, password_hash FROM users WHERE name = ? AND NOT disabled`, name).Scan(&id, &hash)
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil || id == 0 {
		return User{}, errWrongLogin
	}
	return s.user(id)
}

func (s *Store) user(id int64) (User, error) {
	list, err := s.queryUsers(`WHERE id = ?`, id)
	if err != nil {
		return User{}, err
	}
	if len(list) == 0 {
		return User{}, errNotFound
	}
	return list[0], nil
}

func (s *Store) users() ([]User, error) { return s.queryUsers(`ORDER BY name`) }

func (s *Store) queryUsers(where string, args ...any) ([]User, error) {
	rows, err := s.db.Query(`
		SELECT id, name, role, must_change, disabled,
		       coalesce((SELECT group_concat(device_id) FROM device_users WHERE user_id = users.id), '')
		FROM users `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []User{}
	for rows.Next() {
		var u User
		var devices string
		if err := rows.Scan(&u.ID, &u.Name, &u.Role, &u.MustChange, &u.Disabled, &devices); err != nil {
			return nil, err
		}
		u.Devices = strings.FieldsFunc(devices, func(c rune) bool { return c == ',' })
		list = append(list, u)
	}
	return list, rows.Err()
}

// addUser tạo tài khoản. Mật khẩu do quản trị viên đặt nên lần đầu đăng nhập phải đổi.
func (s *Store) addUser(name, password, role string) (int64, error) {
	if name = strings.TrimSpace(name); name == "" || len([]rune(name)) > 32 {
		return 0, errUserName
	}
	if role != "admin" && role != "operator" {
		return 0, errRole
	}
	hash, err := hashPassword(password)
	if err != nil {
		return 0, err
	}
	result, err := s.db.Exec(`
		INSERT INTO users (name, password_hash, role, must_change, created_at) VALUES (?, ?, ?, 1, ?)
		ON CONFLICT DO NOTHING`, name, hash, role, now())
	if err != nil {
		return 0, err
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return 0, errUserTaken
	}
	return result.LastInsertId()
}

// updateUser đổi vai trò, khóa hay mở khóa, và danh sách máy được giao.
func (s *Store) updateUser(u User) error {
	if u.Role != "admin" && u.Role != "operator" {
		return errRole
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // đã Commit thì dòng này không làm gì

	if err := changed(tx.Exec(`UPDATE users SET role = ?, disabled = ? WHERE id = ?`, u.Role, u.Disabled, u.ID)); err != nil {
		return err
	}
	var admins int
	if err := tx.QueryRow(`SELECT count(*) FROM users WHERE role = 'admin' AND NOT disabled`).Scan(&admins); err != nil {
		return err
	}
	if admins == 0 {
		return errLastAdmin
	}
	if _, err := tx.Exec(`DELETE FROM device_users WHERE user_id = ?`, u.ID); err != nil {
		return err
	}
	for _, device := range u.Devices {
		if _, err := tx.Exec(`INSERT INTO device_users (device_id, user_id) VALUES (?, ?)`, device, u.ID); err != nil {
			return err
		}
	}
	if u.Disabled {
		if _, err := tx.Exec(`DELETE FROM sessions WHERE user_id = ?`, u.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// setPassword đổi mật khẩu và xóa mọi phiên đang đăng nhập của người này.
// mustChange: quản trị viên đặt lại hộ thì lần đăng nhập sau phải đổi.
func (s *Store) setPassword(id int64, password string, mustChange bool) error {
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	if err := changed(s.db.Exec(`UPDATE users SET password_hash = ?, must_change = ? WHERE id = ?`, hash, mustChange, id)); err != nil {
		return err
	}
	return s.endSessions(id)
}

// ---------- Phiên đăng nhập ----------

// newSession trả về mã phiên cho cookie. Database chỉ giữ mã băm, nên lộ database cũng không mạo danh được.
func (s *Store) newSession(user int64) (token string, err error) {
	token = newSecret()
	s.db.Exec(`DELETE FROM sessions WHERE expires_at < ?`, time.Now().Unix())
	_, err = s.db.Exec(`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
		hashSecret(token), user, time.Now().Add(sessionTime).Unix())
	return token, err
}

// sessionUser trả về người đang giữ phiên này, và lúc phiên hết hạn.
func (s *Store) sessionUser(token string) (User, time.Time, error) {
	var id, expires int64
	err := s.db.QueryRow(`
		SELECT user_id, expires_at FROM sessions JOIN users ON users.id = user_id
		WHERE token_hash = ? AND expires_at > ? AND NOT disabled`, hashSecret(token), time.Now().Unix()).Scan(&id, &expires)
	if err != nil {
		return User{}, time.Time{}, err
	}
	user, err := s.user(id)
	return user, time.Unix(expires, 0), err
}

func (s *Store) endSession(token string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, hashSecret(token))
	return err
}

func (s *Store) endSessions(user int64) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, user)
	return err
}

// ---------- Quyền dùng máy và nhật ký quản trị ----------

// canUse: quản trị viên dùng mọi máy, người pha chỉ dùng máy được giao.
func (s *Store) canUse(user User, device string) bool {
	var ok bool
	s.db.QueryRow(`
		SELECT EXISTS (SELECT 1 FROM devices WHERE id = ?1)
		   AND (?3 OR EXISTS (SELECT 1 FROM device_users WHERE device_id = ?1 AND user_id = ?2))`,
		device, user.ID, user.admin()).Scan(&ok)
	return ok
}

type AuditLine struct {
	At     string `json:"at"`
	User   string `json:"user"`
	Action string `json:"action"`
	Detail string `json:"detail"`
}

func (s *Store) addAudit(user, action, detail string) {
	s.db.Exec(`INSERT INTO audit (at, user, action, detail) VALUES (?, ?, ?, ?)`, now(), user, action, detail)
}

func (s *Store) audit() ([]AuditLine, error) {
	rows, err := s.db.Query(`SELECT at, user, action, detail FROM audit ORDER BY id DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []AuditLine{}
	for rows.Next() {
		var a AuditLine
		if err := rows.Scan(&a.At, &a.User, &a.Action, &a.Detail); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}
