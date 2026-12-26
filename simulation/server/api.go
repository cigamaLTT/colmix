package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// API là các địa chỉ HTTP mà trang web gọi.
type API struct {
	store   *Store
	hub     *Hub
	fleet   *Fleet
	limiter *limiter
}

func newAPI(store *Store, hub *Hub, fleet *Fleet) http.Handler {
	a := &API{store, hub, fleet, &limiter{tries: map[string][]time.Time{}}}
	mux := http.NewServeMux()
	serveWeb(mux) // giao diện: ai cũng tải được, dữ liệu thì phải đăng nhập

	// Tài khoản của mình
	mux.HandleFunc("POST /api/login", a.login)
	mux.HandleFunc("POST /api/logout", a.logout)
	mux.HandleFunc("POST /api/password", a.changePassword)
	mux.HandleFunc("GET /api/me", a.me)

	// Dữ liệu trực tiếp, server tự lọc theo máy người này được dùng
	mux.HandleFunc("GET /ws", a.signedIn(a.live))

	// Máy
	mux.HandleFunc("GET /api/devices", a.signedIn(a.listDevices))
	mux.HandleFunc("POST /api/devices", a.adminOnly(a.addDevice))
	mux.HandleFunc("PATCH /api/devices/{id}", a.adminOnly(a.renameDevice))
	mux.HandleFunc("POST /api/devices/{id}/key", a.adminOnly(a.renewKey))
	mux.HandleFunc("DELETE /api/devices/{id}", a.adminOnly(a.revokeDevice))
	mux.HandleFunc("POST /api/devices/{id}/calibrate", a.adminOnly(a.calibrate))
	mux.HandleFunc("POST /api/devices/{id}/motor", a.adminOnly(a.testMotor))
	mux.HandleFunc("POST /api/devices/{id}/mix", a.deviceUser(a.mix))
	mux.HandleFunc("POST /api/devices/{id}/stop", a.deviceUser(a.stop))
	mux.HandleFunc("POST /api/devices/{id}/tray", a.deviceUser(a.moveTray))

	// Lịch sử, lọc bằng ?device=&user=&state=&from=&to=
	mux.HandleFunc("GET /api/batches", a.signedIn(a.listBatches))
	mux.HandleFunc("GET /api/batches.csv", a.signedIn(a.exportBatches))

	// Cảnh báo của các máy mình được dùng
	mux.HandleFunc("GET /api/alerts", a.signedIn(a.listAlerts))
	mux.HandleFunc("POST /api/devices/{id}/seen", a.deviceUser(a.seenBatch))

	// Công thức màu, dùng chung
	mux.HandleFunc("GET /api/recipes", a.signedIn(a.listRecipes))
	mux.HandleFunc("POST /api/recipes", a.signedIn(a.addRecipe))
	mux.HandleFunc("DELETE /api/recipes/{id}", a.signedIn(a.deleteRecipe))

	// Người dùng và nhật ký quản trị
	mux.HandleFunc("GET /api/users", a.adminOnly(a.listUsers))
	mux.HandleFunc("POST /api/users", a.adminOnly(a.addUser))
	mux.HandleFunc("PUT /api/users/{id}", a.adminOnly(a.updateUser))
	mux.HandleFunc("POST /api/users/{id}/password", a.adminOnly(a.resetPassword))
	mux.HandleFunc("GET /api/audit", a.adminOnly(a.listAudit))

	// Chặn yêu cầu ghi do trang web khác gửi tới (CSRF): trình duyệt tự ghi nguồn vào yêu cầu
	return http.NewCrossOriginProtection().Handler(mux)
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	user, _, err := a.currentUser(r)
	if err != nil {
		http.Error(w, "cần đăng nhập", http.StatusUnauthorized)
		return
	}
	reply(w, user, nil)
}

func (a *API) live(w http.ResponseWriter, r *http.Request, _ User) {
	a.hub.connect(w, r, func() (User, time.Time, error) { return a.currentUser(r) })
}

// ---------- Máy ----------

func (a *API) listDevices(w http.ResponseWriter, r *http.Request, user User) {
	all, err := a.store.devices()
	list := []Device{}
	for _, d := range all {
		if user.admin() || slices.Contains(user.Devices, d.ID) {
			list = append(list, d)
		}
	}
	reply(w, list, err)
}

// Khóa của máy chỉ hiện đúng một lần, trong mã cài đặt trả về ở đây.
func (a *API) addDevice(w http.ResponseWriter, r *http.Request, user User) {
	var body struct{ Name string }
	if !readJSON(w, r, &body) {
		return
	}
	id, key, err := a.fleet.add(body.Name)
	if err == nil {
		a.store.addAudit(user.Name, "thêm máy", id+" "+body.Name)
	}
	a.replySetup(w, id, key, err)
}

func (a *API) replySetup(w http.ResponseWriter, id, key string, err error) {
	setup := ""
	if err == nil {
		setup, err = a.store.setupCode(id, key)
	}
	reply(w, map[string]string{"id": id, "setup": setup}, err)
}

func (a *API) renameDevice(w http.ResponseWriter, r *http.Request, user User) {
	id := r.PathValue("id")
	var body struct{ Name string }
	if !readJSON(w, r, &body) {
		return
	}
	err := a.store.renameDevice(id, body.Name)
	if err == nil {
		a.store.addAudit(user.Name, "đổi tên máy", id+" "+body.Name)
	}
	reply(w, "ok", err)
}

func (a *API) renewKey(w http.ResponseWriter, r *http.Request, user User) {
	id := r.PathValue("id")
	key, err := a.fleet.renewKey(id)
	if err == nil {
		a.store.addAudit(user.Name, "cấp khóa mới cho máy", id)
	}
	a.replySetup(w, id, key, err)
}

func (a *API) revokeDevice(w http.ResponseWriter, r *http.Request, user User) {
	id := r.PathValue("id")
	err := a.fleet.revoke(id)
	if err == nil {
		a.store.addAudit(user.Name, "thu hồi máy", id)
	}
	reply(w, "ok", err)
}

// findBatches đọc điều kiện lọc trong địa chỉ. Hỏi đích danh máy ngoài quyền thì báo lỗi luôn.
func (a *API) findBatches(w http.ResponseWriter, r *http.Request, user User, limit int) ([]Result, bool) {
	q := r.URL.Query()
	f := Filter{q.Get("device"), q.Get("user"), q.Get("state"), q.Get("from"), q.Get("to"), q.Get("before"), limit}
	if f.Device != "" && !a.store.canUse(user, f.Device) {
		http.Error(w, "bạn không được dùng máy này", http.StatusForbidden)
		return nil, false
	}
	list, err := a.store.batches(user, f)
	if err != nil {
		reply(w, nil, err)
	}
	return list, err == nil
}

func (a *API) listBatches(w http.ResponseWriter, r *http.Request, user User) {
	if list, ok := a.findBatches(w, r, user, 50); ok {
		reply(w, list, nil)
	}
}

// exportBatches trả lịch sử dạng CSV để mở bằng Excel, LibreOffice.
func (a *API) exportBatches(w http.ResponseWriter, r *http.Request, user User) {
	list, ok := a.findBatches(w, r, user, 100000)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="lich-su-pha.csv"`)
	w.Write([]byte("\ufeff")) // cho Excel biết đây là UTF-8
	out := csv.NewWriter(w)
	out.Write([]string{"Giờ xong", "Máy", "Mã mẻ", "Người pha", "Màu", "Kết quả", "Lỗi",
		"Cần C (g)", "Cần M (g)", "Cần Y (g)", "Bơm C (g)", "Bơm M (g)", "Bơm Y (g)"})
	for _, b := range list {
		row := []string{b.FinishedAt, b.Device, b.CommandID, b.User, b.Label, b.State, b.Error}
		for i := range row {
			// Ô bắt đầu bằng các dấu này bị Excel coi là công thức và chạy luôn. Thêm dấu ' để nó chỉ là chữ
			if strings.ContainsAny(short(row[i], 1), "=+-@\t") {
				row[i] = "'" + row[i]
			}
		}
		for _, gram := range append(b.Target[:], b.Gram[:]...) {
			row = append(row, strconv.FormatFloat(gram, 'f', 1, 64))
		}
		out.Write(row)
	}
	out.Flush()
}

func (a *API) mix(w http.ResponseWriter, r *http.Request, user User) {
	id := r.PathValue("id")
	var command MixCommand
	if !readJSON(w, r, &command) {
		return
	}
	if !(command.TotalGram >= 5 && command.TotalGram <= 300) {
		http.Error(w, "cỡ mẻ phải từ 5 đến 300 g", http.StatusBadRequest)
		return
	}
	if !validRatio(command.C, command.M, command.Y) || len(command.Label) > 16 {
		http.Error(w, "ba tỉ lệ phải từ 0 đến 100 và cộng lại bằng 100, tên màu tối đa 16 ký tự không dấu", http.StatusBadRequest)
		return
	}
	command.Action = "mix"
	command.CommandID = "w-" + newSecret()[:16] // ngẫu nhiên, nên hai máy không trùng mã mẻ
	if err := a.store.addOrder(id, command.CommandID, user.ID); err != nil {
		reply(w, nil, err)
		return
	}
	reply(w, command, a.fleet.send(id, command))
}

func (a *API) stop(w http.ResponseWriter, r *http.Request, _ User) {
	reply(w, "ok", a.fleet.send(r.PathValue("id"), map[string]string{"action": "stop"}))
}

// Chỉ có trong mô phỏng: thay tay người nhấc khay (lift), đổ màu (pour), đặt lại (place),
// đặt quả cân mẫu (weight), lấy ra (unweight).
func (a *API) moveTray(w http.ResponseWriter, r *http.Request, _ User) {
	var body struct{ Step string }
	if !readJSON(w, r, &body) {
		return
	}
	reply(w, "ok", a.fleet.send(r.PathValue("id"), map[string]string{"action": "tray", "step": body.Step}))
}

// calibrate gửi một bước hiệu chuẩn. Máy tự đo và tự lưu hệ số vào flash, rồi trả lời qua "reply" và "config".
func (a *API) calibrate(w http.ResponseWriter, r *http.Request, user User) {
	id := r.PathValue("id")
	var command CalibrateCommand
	if !readJSON(w, r, &command) {
		return
	}
	if command.Step == "stir" && (command.Seconds < 0 || command.Seconds > 1800) {
		http.Error(w, "thời gian khuấy từ 0 đến 1800 giây", http.StatusBadRequest)
		return
	}
	needsGram := command.Step == "weight" || command.Step == "bottle"
	if !slices.Contains([]string{"zero", "weight", "tray", "bottle", "pump", "stir"}, command.Step) ||
		command.Color < 0 || command.Color > 2 || needsGram && !(command.Gram >= 10 && command.Gram <= 5000) {
		http.Error(w, "khối lượng phải từ 10 đến 5000 g", http.StatusBadRequest)
		return
	}
	command.Action = "calibrate"
	command.CommandID = "w-" + newSecret()[:16]
	if command.Step == "pump" { // bước này pha thử 30 g một màu, nên cũng có trong lịch sử
		if err := a.store.addOrder(id, command.CommandID, user.ID); err != nil {
			reply(w, nil, err)
			return
		}
	}
	err := a.fleet.send(id, command)
	if err == nil {
		a.store.addAudit(user.Name, "hiệu chuẩn máy", id+", bước "+command.Step)
	}
	reply(w, command, err)
}

// testMotor quay thử một động cơ. Máy không cần hiệu chuẩn hay có khay, nên chỉ quản trị viên được dùng.
func (a *API) testMotor(w http.ResponseWriter, r *http.Request, user User) {
	id := r.PathValue("id")
	var command MotorCommand
	if !readJSON(w, r, &command) {
		return
	}
	if command.Motor < 1 || command.Motor > 4 || !(command.Seconds > 0 && command.Seconds <= 10) {
		http.Error(w, "chỉ có động cơ 1 đến 4, mỗi lần quay tối đa 10 giây", http.StatusBadRequest)
		return
	}
	command.Action = "motor"
	command.CommandID = "w-" + newSecret()[:16]
	err := a.fleet.send(id, command)
	if err == nil {
		a.store.addAudit(user.Name, "thử động cơ", fmt.Sprintf("%s, động cơ %d", id, command.Motor))
	}
	reply(w, command, err)
}

// ---------- Cảnh báo ----------

func (a *API) listAlerts(w http.ResponseWriter, r *http.Request, user User) {
	list, err := a.store.alerts(user)
	reply(w, list, err)
}

// seenBatch: đã xem mẻ lỗi của máy này. Các cảnh báo khác tự hết khi hết chuyện.
func (a *API) seenBatch(w http.ResponseWriter, r *http.Request, _ User) {
	id := r.PathValue("id")
	a.fleet.endAlert(id, alertBatch)
	reply(w, "ok", nil)
}

// ---------- Công thức màu ----------

func (a *API) listRecipes(w http.ResponseWriter, r *http.Request, user User) {
	list, err := a.store.recipes(user)
	reply(w, list, err)
}

func (a *API) addRecipe(w http.ResponseWriter, r *http.Request, user User) {
	var recipe Recipe
	if !readJSON(w, r, &recipe) {
		return
	}
	recipe.Name = strings.TrimSpace(recipe.Name)
	if length := len([]rune(recipe.Name)); length < 1 || length > 16 || !validRatio(recipe.C, recipe.M, recipe.Y) {
		http.Error(w, "tên màu phải từ 1 đến 16 ký tự, ba tỉ lệ phải cộng lại bằng 100", http.StatusBadRequest)
		return
	}
	reply(w, "ok", a.store.saveRecipe(recipe, user.ID))
}

func (a *API) deleteRecipe(w http.ResponseWriter, r *http.Request, user User) {
	reply(w, "ok", a.store.deleteRecipe(r.PathValue("id"), user))
}

// validRatio: ba tỉ lệ từ 0 đến 100, cộng lại bằng 100 (cho lệch một chút vì làm tròn).
func validRatio(parts ...float64) bool {
	total := 0.0
	for _, part := range parts {
		if !(part >= 0 && part <= 100) { // viết kiểu này thì NaN cũng bị loại
			return false
		}
		total += part
	}
	return math.Abs(total-100) <= 0.5
}

// ---------- Người dùng ----------

func (a *API) listUsers(w http.ResponseWriter, r *http.Request, _ User) {
	list, err := a.store.users()
	reply(w, list, err)
}

func (a *API) addUser(w http.ResponseWriter, r *http.Request, user User) {
	var body struct{ Name, Password, Role string }
	if !readJSON(w, r, &body) {
		return
	}
	id, err := a.store.addUser(body.Name, body.Password, body.Role)
	if err == nil {
		a.store.addAudit(user.Name, "thêm người dùng", body.Name+", vai trò "+body.Role)
	}
	reply(w, map[string]int64{"id": id}, err)
}

// updateUser đổi quyền rồi ngắt các trang người đó đang mở, để quyền mới có tác dụng ngay.
func (a *API) updateUser(w http.ResponseWriter, r *http.Request, user User) {
	var target User
	if !readJSON(w, r, &target) {
		return
	}
	target.ID, _ = strconv.ParseInt(r.PathValue("id"), 10, 64)
	err := a.store.updateUser(target)
	if err == nil {
		saved, _ := a.store.user(target.ID)
		detail := fmt.Sprintf("%s: vai trò %s, máy %s", saved.Name, saved.Role, strings.Join(saved.Devices, " "))
		if saved.Disabled {
			detail += ", bị khóa"
		}
		a.store.addAudit(user.Name, "sửa người dùng", detail)
		a.hub.kick(target.ID)
	}
	reply(w, "ok", err)
}

func (a *API) resetPassword(w http.ResponseWriter, r *http.Request, user User) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var body struct{ Password string }
	if !readJSON(w, r, &body) {
		return
	}
	err := a.store.setPassword(id, body.Password, true)
	if err == nil {
		target, _ := a.store.user(id)
		a.store.addAudit(user.Name, "đặt lại mật khẩu", target.Name)
		a.hub.kick(id)
	}
	reply(w, "ok", err)
}

func (a *API) listAudit(w http.ResponseWriter, r *http.Request, _ User) {
	list, err := a.store.audit()
	reply(w, list, err)
}

// ---------- Hàm dùng chung ----------

// readJSON đọc nội dung yêu cầu, tối đa 16 KB. Sai thì báo lỗi luôn và trả về false.
func readJSON(w http.ResponseWriter, r *http.Request, out any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(out); err != nil {
		http.Error(w, "nội dung gửi lên không đúng", http.StatusBadRequest)
		return false
	}
	return true
}

// Lỗi do người dùng thì trả đúng mã HTTP và lời giải thích; lỗi khác là lỗi của server.
var errorCodes = map[error]int{
	errNotFound: http.StatusNotFound, errOffline: http.StatusServiceUnavailable, errWrongLogin: http.StatusUnauthorized,
	errPassword: http.StatusBadRequest, errUserName: http.StatusBadRequest, errRole: http.StatusBadRequest,
	errDeviceName: http.StatusBadRequest, errUserTaken: http.StatusConflict, errRecipeName: http.StatusConflict,
	errLastAdmin: http.StatusConflict,
}

// reply trả JSON, hoặc báo lỗi nếu có.
func reply(w http.ResponseWriter, data any, err error) {
	if err != nil {
		for known, code := range errorCodes {
			if errors.Is(err, known) {
				http.Error(w, err.Error(), code)
				return
			}
		}
		log.Print("lỗi: ", err)
		http.Error(w, "server gặp lỗi, xem nhật ký của server", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// short cắt bớt chữ quá dài trước khi ghi vào nhật ký.
func short(text string, limit int) string {
	if letters := []rune(text); len(letters) > limit {
		return string(letters[:limit])
	}
	return text
}
