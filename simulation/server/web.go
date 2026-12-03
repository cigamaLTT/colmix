package main

import (
	"bytes"
	"compress/gzip"
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

// Giao diện viết bằng React trong web/src. Lệnh "npm run build" dịch nó thành các file tĩnh trong
// web/dist, rồi các file đó được nhúng vào file chạy của server.
//
//go:embed web/dist
var webFiles embed.FS

// Trình duyệt chỉ được chạy code và lấy dữ liệu từ chính server này. Nhờ vậy lỡ có chỗ nào để lọt
// đoạn script lạ vào trang thì đoạn đó cũng không chạy. style-src mở cho thuộc tính style.
const pagePolicy = "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

// serveWeb trả giao diện, và cho trình duyệt giữ lại các file để lần sau mở nhanh.
//
// File trong assets/ có mã tính từ nội dung ngay trong tên, ví dụ index-3fa9c1d2.js. Sửa file là
// tên đổi theo, nên trình duyệt giữ mãi được. Trang chủ thì luôn hỏi lại server, vì nó cho biết
// tên file hiện tại.
func serveWeb(mux *http.ServeMux) {
	files, _ := fs.Sub(webFiles, "web/dist")
	fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, _ error) error {
		if entry.IsDir() {
			return nil
		}
		data, _ := fs.ReadFile(files, name)
		switch {
		case name == "index.html":
			mux.HandleFunc("GET /{$}", sendFile(name, data, "no-cache"))
		case strings.HasPrefix(name, "assets/"):
			mux.HandleFunc("GET /"+name, sendFile(name, data, "public, max-age=31536000, immutable"))
		default:
			mux.HandleFunc("GET /"+name, sendFile(name, data, "public, max-age=3600"))
		}
		return nil
	})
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
		w.Header().Set("Content-Security-Policy", pagePolicy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Vary", "Accept-Encoding")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			w.Write(packed.Bytes())
			return
		}
		w.Write(data)
	}
}
