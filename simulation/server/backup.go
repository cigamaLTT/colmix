package main

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"
)

const keepBackups = 14 // số bản giữ lại, mỗi ngày một bản

// backupDaily sao lưu database mỗi ngày một lần, chạy suốt đời server.
// Xem lại mỗi giờ thay vì chờ đúng 24 giờ, để máy tắt qua đêm thì sáng bật lên là có bản mới.
func (s *Store) backupDaily(folder string) {
	for {
		if err := s.backup(folder, time.Now()); err != nil {
			log.Print("không sao lưu được database: ", err)
		}
		time.Sleep(time.Hour)
	}
}

// backup chép database ra <folder>/colmix-<ngày>.db rồi xóa các bản cũ. Hôm nay có rồi thì thôi.
// Dùng VACUUM INTO chứ không chép file: đang ghi dở thì chép file ra bản hỏng.
func (s *Store) backup(folder string, day time.Time) error {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	path := filepath.Join(folder, "colmix-"+day.Format("2006-01-02")+".db")
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	temp := path + ".tam" // ghi xong mới đổi tên, nên bản nào có tên đúng là bản đủ
	os.Remove(temp)
	if _, err := s.db.Exec(`VACUUM INTO ?`, temp); err != nil {
		return err
	}
	if err := os.Chmod(temp, 0o600); err != nil {
		return err
	}
	if err := os.Rename(temp, path); err != nil {
		return err
	}
	log.Print("đã sao lưu database vào ", path)

	files, err := filepath.Glob(filepath.Join(folder, "colmix-????-??-??.db")) // đã xếp theo tên, tức là theo ngày
	for len(files) > keepBackups {
		err = errors.Join(err, os.Remove(files[0]))
		files = files[1:]
	}
	return err
}
