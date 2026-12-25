package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

//go:embed web
var webFiles embed.FS

// serveWeb trả giao diện, và cho trình duyệt giữ lại các file để lần sau mở nhanh.
//
// Mỗi file có địa chỉ chứa mã phiên bản, ví dụ /v/3fa9c1d2e4/app.js. Mã này tính từ nội dung
// tất cả các file, nên sửa bất kỳ file nào là địa chỉ đổi theo và trình duyệt phải tải bản mới.
// Riêng trang chủ thì luôn hỏi lại server, vì nó cho biết mã phiên bản hiện tại.
func serveWeb(mux *http.ServeMux) {
	files := map[string][]byte{}
	hash := sha256.New()
	fs.WalkDir(webFiles, "web", func(name string, entry fs.DirEntry, _ error) error {
		if !entry.IsDir() {
			data, _ := webFiles.ReadFile(name)
			files[strings.TrimPrefix(name, "web/")] = data
			fmt.Fprintln(hash, name, len(data))
			hash.Write(data)
		}
		return nil
	})
	folder := fmt.Sprintf("/v/%x/", hash.Sum(nil)[:5])

	page := strings.NewReplacer(
		`href="style.css"`, `href="`+folder+`style.css"`,
		`src="pha-mau.js"`, `src="`+folder+`pha-mau.js"`,
		`src="app.js"`, `src="`+folder+`app.js"`,
		`"./three/`, `"`+folder+`three/`,
	).Replace(string(files["index.html"]))
	mux.HandleFunc("GET /{$}", sendFile("index.html", []byte(page), "no-cache"))

	// Trang danh sách máy và trang đăng nhập, tạm dùng đến khi có giao diện React
	for _, name := range []string{"may.html", "dang-nhap.html"} {
		mux.HandleFunc("GET /"+name, sendFile(name, files[name], "no-cache"))
	}

	for name, data := range files {
		mux.HandleFunc("GET "+folder+name, sendFile(name, data, "private, max-age=31536000, immutable"))
	}
}

// sendFile nén sẵn một lần lúc khởi động, để gửi qua mạng nhanh hơn.
func sendFile(name string, data []byte, cache string) http.HandlerFunc {
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	writer.Write(data)
	writer.Close()

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", mime.TypeByExtension(path.Ext(name)))
		w.Header().Set("Cache-Control", cache)
		w.Header().Set("Vary", "Accept-Encoding")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			w.Write(packed.Bytes())
			return
		}
		w.Write(data)
	}
}
