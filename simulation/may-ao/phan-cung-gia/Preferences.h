#pragma once
#include "Arduino.h"
struct Preferences {
  std::string f(const char* k) { return std::string(getenv("NVS")) + "." + k; }
  void begin(const char*) {}
  void putBytes(const char* k, const void* p, size_t n) {
    FILE* x = fopen(f(k).c_str(), "wb");
    fwrite(p, 1, n, x);
    fclose(x);
  }
  void getBytes(const char* k, void* p, size_t n) {
    if (FILE* x = fopen(f(k).c_str(), "rb")) {
      fread(p, 1, n, x);
      fclose(x);
    }
  }
  void putInt(const char* k, int v) { putBytes(k, &v, 4); }
  int getInt(const char* k, int d) {
    getBytes(k, &d, 4);
    return d;
  }
};
