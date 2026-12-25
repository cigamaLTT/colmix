package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Chạy lại bao nhiêu lần cũng chỉ có ba máy ảo, kể cả khi máy đã lấy mã cài đặt đi.
func TestThemMayAo(t *testing.T) {
	store := testFleet(t).store
	folder := t.TempDir()
	for range 2 {
		if err := addVirtualDevices(store, 3, folder); err != nil {
			t.Fatal(err)
		}
		os.Remove(filepath.Join(folder, "2", "cai-dat.json"))
	}
	if list, _ := store.devices(); len(list) != 3 {
		t.Errorf("có %d máy, cần 3", len(list))
	}
	if info, err := os.Stat(filepath.Join(folder, "1", "cai-dat.json")); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mã cài đặt phải chỉ chủ máy đọc được: %v", err)
	}
}
