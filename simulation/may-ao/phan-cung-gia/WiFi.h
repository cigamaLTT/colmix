#pragma once
#include <netdb.h>
#include <poll.h>
#include <signal.h>
#include <sys/socket.h>
#include <unistd.h>

#include "Client.h"
#define WIFI_STA 1
#define WIFI_AP_STA 3
#define WL_NO_SSID_AVAIL 1
#define WL_CONNECTED 3
#define WL_DISCONNECTED 6
extern bool wifiUp;
extern bool wifiHang;  // mạng treo đúng lúc gửi một dòng nhật ký: vẫn nối, nhưng đứng chờ mãi
struct WiFiT {
  void mode(int) {}
  // Wi-Fi giả để thử trang cài đặt: tên "khong-co" là không thấy mạng, mật khẩu "sai-mat-khau" là sai
  std::string name, pass;
  void begin(const char* n, const char* p) { name = n, pass = p; }
  void disconnect() { name = pass = ""; }
  int scanNetworks() { return 3; }
  String SSID(int i) { return String(std::string(i == 0 ? "Nhà & vườn" : "<b>Quán</b>")); }
  void softAP(const char*, const char*) {}
  void setAutoReconnect(bool) {}
  void setSleep(bool) {}
  int status() {
    if (name == "khong-co") return WL_NO_SSID_AVAIL;
    if (pass == "sai-mat-khau") return WL_DISCONNECTED;
    return wifiUp ? WL_CONNECTED : 0;
  }
};
extern WiFiT WiFi;
struct WiFiClient : Client {
  int fd = -1;
  int connect(IPAddress, uint16_t) override { return 0; }
  int connect(const char* h, uint16_t p) override {
    stop();
    addrinfo hi{}, *r;
    hi.ai_socktype = SOCK_STREAM;
    if (!wifiUp || getaddrinfo(h, std::to_string(p).c_str(), &hi, &r)) return 0;
    for (auto x = r; x; x = x->ai_next) {
      fd = socket(x->ai_family, SOCK_STREAM, 0);
      if (!::connect(fd, x->ai_addr, x->ai_addrlen)) return 1;
      close(fd);
    }
    fd = -1;
    return 0;
  }
  size_t write(uint8_t b) override { return write(&b, 1); }
  size_t write(const uint8_t* b, size_t n) override {
    while (wifiHang && memmem(b, n, "/log", 4)) delay(20);
    ssize_t k = send(fd, b, n, MSG_NOSIGNAL);
    return k < 0 ? 0 : k;
  }
  int available() override {
    if (fd < 0) return 0;
    pollfd p{fd, POLLIN, 0};
    if (poll(&p, 1, 0) < 1) return 0;
    char c;
    int k = recv(fd, &c, 1, MSG_PEEK);
    if (k <= 0) {
      stop();
      return 0;
    }
    return 1;
  }
  int read() override {
    uint8_t b;
    return recv(fd, &b, 1, 0) == 1 ? b : -1;
  }
  int read(uint8_t* b, size_t n) override { return recv(fd, b, n, 0); }
  int peek() override { return -1; }
  void flush() override {}
  void stop() override {
    if (fd >= 0) close(fd);
    fd = -1;
  }
  uint8_t connected() override {
    if (!wifiUp) stop();
    available();
    return fd >= 0;
  }
  operator bool() override { return fd >= 0; }
};
