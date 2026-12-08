#pragma once
#include <arpa/inet.h>
#include <netinet/in.h>

#include <functional>
#include <map>

#include "WiFi.h"
#define HTTP_GET 'G'
#define HTTP_POST 'P'
// Web server nhỏ, cùng cách dùng với thư viện WebServer của ESP32. Máy ảo không phát được Wi-Fi,
// nên thay cho http://192.168.4.1 thì mở http://localhost:<TRANG_CAI_DAT>.
struct WebServer {
  int door = -1, guest = -1;
  std::map<std::string, std::function<void()>> pages;
  std::map<std::string, std::string> args;

  WebServer(int) {}
  void on(const char* path, char method, std::function<void()> run) { pages[method + std::string(path)] = run; }
  String arg(const char* name) { return args[name]; }

  void begin() {
    const char* port = getenv("TRANG_CAI_DAT");
    if (!port) return;
    door = socket(AF_INET, SOCK_STREAM | SOCK_CLOEXEC, 0);
    int yes = 1;
    setsockopt(door, SOL_SOCKET, SO_REUSEADDR, &yes, sizeof(yes));
    sockaddr_in here{AF_INET, htons(atoi(port)), {htonl(INADDR_LOOPBACK)}};
    if (bind(door, (sockaddr*)&here, sizeof(here)) || listen(door, 4)) perror("trang cài đặt");
  }

  void handleClient() {
    pollfd p{door, POLLIN, 0};
    if (door < 0 || poll(&p, 1, 0) < 1) return;
    guest = accept4(door, nullptr, nullptr, SOCK_CLOEXEC);
    timeval limit{2, 0};
    setsockopt(guest, SOL_SOCKET, SO_RCVTIMEO, &limit, sizeof(limit));
    std::string text;
    char part[4096];
    size_t end = std::string::npos, need = 0;
    while (end == std::string::npos || text.size() < end + 4 + need) {
      ssize_t n = recv(guest, part, sizeof(part), 0);
      if (n <= 0) break;
      text.append(part, n);
      if (end != std::string::npos || (end = text.find("\r\n\r\n")) == std::string::npos) continue;
      if (const char* length = strcasestr(text.c_str(), "Content-Length:")) need = atoi(length + 15);
    }
    if (end != std::string::npos) {
      readForm(text.substr(end + 4));
      size_t from = text.find(' ') + 1;
      auto page = pages.find(text[0] + text.substr(from, text.find(' ', from) - from));
      if (page != pages.end()) page->second();
      else send(404, "text/plain", "");
    }
    close(guest);
  }

  void send(int code, const char* type, const char* body) {
    std::string all = "HTTP/1.1 " + std::to_string(code) + " OK\r\nConnection: close\r\nContent-Type: " + type +
                      "\r\nContent-Length: " + std::to_string(strlen(body)) + "\r\n\r\n" + body;
    ::send(guest, all.data(), all.size(), MSG_NOSIGNAL);
  }

  // Tách "wifi=Nha+minh&pass=%31" thành từng ô
  void readForm(const std::string& body) {
    args.clear();
    std::string name, value, *now = &name;
    for (size_t i = 0; i <= body.size(); i++) {
      if (i == body.size() || body[i] == '&') {
        args[name] = value;
        name = value = "";
        now = &name;
      } else if (body[i] == '=') now = &value;
      else if (body[i] == '+') *now += ' ';
      else if (body[i] == '%') {
        *now += (char)strtol(body.substr(i + 1, 2).c_str(), nullptr, 16);
        i += 2;
      } else *now += body[i];
    }
  }
};
