package main

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// Trang chủ phải nhắc tới đúng các file đã nhúng, và trình duyệt được giữ các file đó.
func TestGiaoDien(t *testing.T) {
	s := testSite(t)
	get := func(path string) (*http.Response, string) {
		response, err := http.Get(s.url + path)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		return response, string(body)
	}

	response, page := get("/")
	if response.StatusCode != 200 || response.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("trang chủ: mã %d, %q", response.StatusCode, response.Header.Get("Cache-Control"))
	}
	if !strings.Contains(response.Header.Get("Content-Security-Policy"), "default-src 'self'") {
		t.Error("trang chủ thiếu Content-Security-Policy")
	}
	files := regexp.MustCompile(`/assets/[^"]+`).FindAllString(page, -1)
	if len(files) < 2 {
		t.Fatalf("trang chủ phải có file js và css, chỉ thấy %v", files)
	}
	for _, file := range files {
		response, body := get(file)
		if response.StatusCode != 200 || body == "" || !strings.Contains(response.Header.Get("Cache-Control"), "immutable") {
			t.Errorf("%s: mã %d, %q", file, response.StatusCode, response.Header.Get("Cache-Control"))
		}
	}
	if response, _ := get("/khong-co"); response.StatusCode != 404 {
		t.Errorf("trang không có thật trả mã %d", response.StatusCode)
	}
}
