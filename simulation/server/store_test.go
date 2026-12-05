package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	store, err := openStore(filepath.Join(t.TempDir(), "test.db"), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.db.Close() })
	return store
}

// deviceBatches: mọi mẻ của một máy, nhìn bằng mắt quản trị viên.
func (s *Store) deviceBatches(device string) ([]Result, error) {
	return s.batches(User{Role: "admin"}, Filter{Device: device, Limit: 100})
}

// Database của bản một máy: cùng bảng như trước khi có user_version, thêm hai mẻ và một công thức riêng.
func oldDatabase(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "gouache-cmy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`
		CREATE TABLE recipes (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE, c REAL NOT NULL, m REAL NOT NULL, y REAL NOT NULL);
		CREATE TABLE batches (command_id TEXT PRIMARY KEY, label TEXT NOT NULL, state TEXT NOT NULL, error TEXT NOT NULL,
			target_c REAL, target_m REAL, target_y REAL, gram_c REAL, gram_m REAL, gram_y REAL, finished_at TEXT NOT NULL);
		INSERT INTO recipes (name, c, m, y) VALUES ('Màu của tôi', 10, 20, 70);
		INSERT INTO batches VALUES ('web-1', 'Cam', 'DONE', '', 0, 9, 21, 0, 8.9, 20.8, '2026-12-24 10:00:00'),
		                           ('web-2', 'Tim', 'ERROR', 'Nghet ong/het mau', 60, 40, 0, 12, 0, 0, '2026-12-24 11:00:00');`)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNangCapGiuDuLieuCu(t *testing.T) {
	old := oldDatabase(t)
	path := filepath.Join(t.TempDir(), "colmix.db")
	store, err := openStore(path, old)
	if err != nil {
		t.Fatal(err)
	}

	list, err := store.deviceBatches("may-01")
	if err != nil || len(list) != 2 {
		t.Fatalf("cần 2 mẻ cũ, có %d (%v)", len(list), err)
	}
	if got := list[1]; got.CommandID != "web-1" || got.Gram != [3]float64{0, 8.9, 20.8} || got.FinishedAt != "2026-12-24 10:00:00" {
		t.Errorf("mẻ cũ bị sai: %+v", got)
	}
	recipes, _ := store.recipes(User{})
	if len(recipes) != 1 || recipes[0].Name != "Màu của tôi" {
		t.Errorf("công thức cũ bị sai: %+v", recipes)
	}
	store.db.Close()

	// Mở lại lần nữa thì không nâng cấp lại, không chép đè
	store, err = openStore(path, old)
	if err != nil {
		t.Fatal(err)
	}
	defer store.db.Close()
	if list, _ := store.deviceBatches("may-01"); len(list) != 2 {
		t.Errorf("mở lại còn %d mẻ", len(list))
	}
}

func TestDatabaseMoiHonThiKhongMo(t *testing.T) {
	store := testStore(t)
	store.db.Exec(`PRAGMA user_version = 999`)
	if err := migrate(store.db, ""); err == nil {
		t.Error("phải từ chối database của bản mới hơn")
	}
}

func TestMaMeTrungGiuaHaiMay(t *testing.T) {
	store := testStore(t)
	a, _, _ := store.addDevice("A")
	b, _, _ := store.addDevice("B")
	for _, id := range []string{a, b, a} { // máy A gửi lại lần nữa
		if _, err := store.saveResult(Result{Device: id, CommandID: "l-1", Label: id, State: "DONE"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{a, b} {
		if list, _ := store.deviceBatches(id); len(list) != 1 || list[0].Label != id {
			t.Errorf("máy %s: %+v", id, list)
		}
	}
}

func TestMaMayKhongDungLai(t *testing.T) {
	store := testStore(t)
	first, _, _ := store.addDevice("A")
	store.revokeDevice(first)
	second, _, err := store.addDevice("B")
	if err != nil || first != "may-01" || second != "may-02" {
		t.Errorf("mã máy: %q rồi %q (%v)", first, second, err)
	}
}
