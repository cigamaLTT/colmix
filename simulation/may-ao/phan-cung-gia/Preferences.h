#pragma once
#include "Arduino.h"
// Flash giả: mỗi khóa là một file <NVS>/<vùng>.<khóa>. Ghi ra file tạm rồi mới đổi tên,
// để tắt máy giữa chừng thì còn nguyên bản cũ, giống NVS thật.
struct Preferences {
  std::string space;
  std::string f(const char* k) { return std::string(getenv("NVS")) + "/" + space + "." + k; }
  void begin(const char* name) { space = name; }
  size_t putBytes(const char* k, const void* p, size_t n) {
    std::string path = f(k), temp = path + ".moi";
    FILE* x = fopen(temp.c_str(), "wb");
    if (!x) return 0;
    size_t done = fwrite(p, 1, n, x);
    fclose(x);
    return rename(temp.c_str(), path.c_str()) ? 0 : done;
  }
  size_t getBytes(const char* k, void* p, size_t n) {
    FILE* x = fopen(f(k).c_str(), "rb");
    if (!x) return 0;
    size_t done = fread(p, 1, n, x);
    fclose(x);
    return done;
  }
  bool isKey(const char* k) { return access(f(k).c_str(), F_OK) == 0; }
  bool remove(const char* k) { return unlink(f(k).c_str()) == 0; }
  size_t putInt(const char* k, int v) { return putBytes(k, &v, 4); }
  int getInt(const char* k, int d) {
    getBytes(k, &d, 4);
    return d;
  }
  size_t putString(const char* k, const char* v) { return putBytes(k, v, strlen(v)); }
  String getString(const char* k, const char* d) {
    if (!isKey(k)) return String(d);
    std::string text(4000, '\0');
    text.resize(getBytes(k, &text[0], text.size()));
    return text;
  }
};
