package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Sao lưu trong lúc server đang chạy, rồi mở bản sao lên dùng được: đó mới là sao lưu.
func TestSaoLuuVaKhoiPhuc(t *testing.T) {
	store := testStore(t)
	id, _, _ := store.addDevice("A")
	store.saveResult(Result{Device: id, CommandID: "w-1", Label: "Cam", State: "DONE"})
	folder := filepath.Join(t.TempDir(), "sao-luu")
	day := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	for i := range 20 {
		if err := store.backup(folder, day.AddDate(0, 0, i)); err != nil {
			t.Fatal(err)
		}
	}
	store.saveResult(Result{Device: id, CommandID: "w-2", Label: "Cam", State: "DONE"})
	if err := store.backup(folder, day.AddDate(0, 0, 19)); err != nil { // cùng ngày thì không ghi đè
		t.Fatal(err)
	}

	files, _ := filepath.Glob(folder + "/*")
	if len(files) != keepBackups || filepath.Base(files[0]) != "colmix-2026-12-07.db" {
		t.Errorf("phải còn %d bản mới nhất, có %v", keepBackups, files)
	}
	last := files[len(files)-1]
	if info, _ := os.Stat(last); info.Mode().Perm() != 0o600 {
		t.Errorf("bản sao lưu có mã băm mật khẩu và khóa CA, người khác không được đọc: %v", info.Mode())
	}
	restored, err := openStore(last, "")
	if err != nil {
		t.Fatal(err)
	}
	defer restored.db.Close()
	if list, _ := restored.deviceBatches(id); len(list) != 1 || list[0].CommandID != "w-1" {
		t.Errorf("bản khôi phục sai: %+v", list)
	}
}
