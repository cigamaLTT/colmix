package main

import (
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Đăng nhập xong thì trình duyệt giữ mã phiên trong cookie này và tự gửi kèm mọi yêu cầu.
const cookieName = "phien"

func setCookie(w http.ResponseWriter, r *http.Request, token string, seconds int) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", MaxAge: seconds,
		HttpOnly: true,                    // JavaScript không đọc được
		SameSite: http.SameSiteStrictMode, // trang khác gọi sang thì không gửi kèm
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	})
}

// currentUser đọc cookie, trả về người đang đăng nhập và lúc phiên hết hạn.
func (a *API) currentUser(r *http.Request) (User, time.Time, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return User{}, time.Time{}, err
	}
	return a.store.sessionUser(cookie.Value)
}

// Mỗi địa chỉ API phải đi qua một trong ba cửa dưới đây. Kiểm tra ở server, vì ẩn nút trên web thì
// vẫn gọi thẳng API được.

type userHandler func(w http.ResponseWriter, r *http.Request, user User)

// signedIn: chỉ cần đăng nhập. Mật khẩu còn là bản được cấp thì phải đổi trước đã.
func (a *API) signedIn(next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, _, err := a.currentUser(r)
		if err != nil {
			http.Error(w, "cần đăng nhập", http.StatusUnauthorized)
			return
		}
		if user.MustChange {
			http.Error(w, "cần đổi mật khẩu trước", http.StatusForbidden)
			return
		}
		next(w, r, user)
	}
}

// adminOnly: chỉ quản trị viên.
func (a *API) adminOnly(next userHandler) http.HandlerFunc {
	return a.signedIn(func(w http.ResponseWriter, r *http.Request, user User) {
		if !user.admin() {
			http.Error(w, "chỉ quản trị viên được làm việc này", http.StatusForbidden)
			return
		}
		next(w, r, user)
	})
}

// deviceUser: chỉ người được giao máy ghi trong địa chỉ /api/devices/{id}/...
func (a *API) deviceUser(next userHandler) http.HandlerFunc {
	return a.signedIn(func(w http.ResponseWriter, r *http.Request, user User) {
		if !a.store.canUse(user, r.PathValue("id")) {
			http.Error(w, "bạn không được dùng máy này", http.StatusForbidden)
			return
		}
		next(w, r, user)
	})
}

// ---------- Giới hạn số lần đăng nhập sai ----------

const (
	loginWindow     = 15 * time.Minute
	loginsPerName   = 5   // cùng địa chỉ mạng, cùng tên đăng nhập
	loginsPerSource = 100 // cùng địa chỉ mạng, mọi tên, tính cả lần đúng
)

// limiter đếm số lần thử trong 15 phút. Đếm TRƯỚC khi so mật khẩu, nên gửi hàng loạt cùng lúc
// cũng không lách được.
type limiter struct {
	mu    sync.Mutex
	tries map[string][]time.Time
}

// take xin một lượt thử, trả về false nếu đã hết lượt.
func (l *limiter) take(key string, limit int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.tries) > 10000 { // dọn các khóa cũ để không phình bộ nhớ
		for k, times := range l.tries {
			if time.Since(times[len(times)-1]) > loginWindow {
				delete(l.tries, k)
			}
		}
	}
	recent := []time.Time{}
	for _, t := range l.tries[key] {
		if time.Since(t) < loginWindow {
			recent = append(recent, t)
		}
	}
	if len(recent) >= limit {
		return false
	}
	l.tries[key] = append(recent, time.Now())
	return true
}

func (l *limiter) clear(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.tries, key)
}

// clientIP là địa chỉ người gọi. Chạy sau proxy (Caddy) thì mọi yêu cầu đều đến từ proxy, nên phải lấy
// địa chỉ do proxy ghi thêm vào cuối X-Forwarded-For. Không có proxy thì ai cũng tự ghi được
// dòng này, nên chỉ tin khi TRUST_PROXY=1.
func clientIP(r *http.Request) string {
	if os.Getenv("TRUST_PROXY") == "1" {
		if list := r.Header.Get("X-Forwarded-For"); list != "" {
			return strings.TrimSpace(list[strings.LastIndex(list, ",")+1:])
		}
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var body struct{ Name, Password string }
	if !readJSON(w, r, &body) {
		return
	}
	source := clientIP(r)
	perName := source + " " + strings.ToLower(strings.TrimSpace(body.Name))
	if !a.limiter.take(source, loginsPerSource) || !a.limiter.take(perName, loginsPerName) {
		http.Error(w, "sai quá nhiều lần, hãy thử lại sau 15 phút", http.StatusTooManyRequests)
		return
	}
	user, err := a.store.checkPassword(strings.TrimSpace(body.Name), body.Password)
	if err != nil {
		a.store.addAudit(short(body.Name, 32), "đăng nhập sai", "từ "+source)
		reply(w, nil, err)
		return
	}
	a.limiter.clear(perName)
	a.startSession(w, r, user)
}

func (a *API) startSession(w http.ResponseWriter, r *http.Request, user User) {
	token, err := a.store.newSession(user.ID)
	if err == nil {
		setCookie(w, r, token, int(sessionTime.Seconds()))
	}
	reply(w, user, err)
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		if user, _, err := a.store.sessionUser(cookie.Value); err == nil {
			a.store.endSession(cookie.Value)
			a.hub.kick(user.ID) // tab khác còn đăng nhập thì sẽ tự nối lại
		}
	}
	setCookie(w, r, "", -1)
	reply(w, "ok", nil)
}

// changePassword phải nhập lại mật khẩu cũ. Đổi xong thì mọi nơi khác bị đăng xuất.
func (a *API) changePassword(w http.ResponseWriter, r *http.Request) {
	user, _, err := a.currentUser(r)
	if err != nil {
		http.Error(w, "cần đăng nhập", http.StatusUnauthorized)
		return
	}
	var body struct{ Old, New string }
	if !readJSON(w, r, &body) {
		return
	}
	key := "đổi mật khẩu " + user.Name
	if !a.limiter.take(key, loginsPerName) {
		http.Error(w, "sai quá nhiều lần, hãy thử lại sau 15 phút", http.StatusTooManyRequests)
		return
	}
	if _, err := a.store.checkPassword(user.Name, body.Old); err != nil {
		http.Error(w, "mật khẩu cũ không đúng", http.StatusForbidden)
		return
	}
	if body.Old == body.New {
		http.Error(w, "mật khẩu mới phải khác mật khẩu cũ", http.StatusBadRequest)
		return
	}
	if err := a.store.setPassword(user.ID, body.New, false); err != nil {
		reply(w, nil, err)
		return
	}
	a.limiter.clear(key)
	a.hub.kick(user.ID)
	user.MustChange = false
	a.startSession(w, r, user)
}
