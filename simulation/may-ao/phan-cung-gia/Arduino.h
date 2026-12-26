#pragma once
#include <algorithm>
#include <chrono>
#include <cmath>
#include <condition_variable>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <mutex>
#include <random>
#include <string>
#include <thread>
#include <unistd.h>
using std::max;
using std::min;
typedef uint8_t byte;
typedef bool boolean;
#define HIGH 1
#define LOW 0
#define INPUT 0
#define OUTPUT 1
#define INPUT_PULLUP 2
#define HEX 16
#define PROGMEM
#define pgm_read_byte_near(x) (*(x))
#define constrain(x, a, b) ((x) < (a) ? (a) : (x) > (b) ? (b) : (x))
// TOC_DO=5 thì đồng hồ của máy ảo chạy nhanh gấp 5, dùng khi chạy test
inline double clockSpeed() {
  static double speed = getenv("TOC_DO") ? atof(getenv("TOC_DO")) : 1;
  return speed;
}
inline uint32_t millis() {
  static auto t = std::chrono::steady_clock::now();
  return std::chrono::duration<double, std::milli>(std::chrono::steady_clock::now() - t).count() * clockSpeed();
}
inline void delay(uint32_t ms) { std::this_thread::sleep_for(std::chrono::duration<double, std::milli>(ms / clockSpeed())); }
inline void delayMicroseconds(int) {}
inline void yield() {}
extern volatile int pinv[64];
inline void pinMode(int, int) {}
inline void (*faultHandler)() = nullptr;
// Chân 26 là EEP của DRV8833. Driver vừa thức dậy thì ULT nháy một cái, như trên máy thật.
inline void digitalWrite(int p, int v) {
  bool waking = p == 26 && v == HIGH && pinv[p] == LOW;
  pinv[p] = v;
  if (waking && faultHandler) faultHandler();
}
inline int digitalRead(int p) { return pinv[p]; }
#define FALLING 2
#define IRAM_ATTR
#define digitalPinToInterrupt(p) (p)
inline void attachInterrupt(int, void (*handler)(), int) { faultHandler = handler; }
inline void analogWrite(int p, int v) { pinv[p] = v; }
inline uint32_t esp_random() {
  static std::random_device r;
  return r();
}
struct String : std::string {
  using std::string::string;
  String(uint32_t v, int) {
    char b[16];
    sprintf(b, "%x", v);
    assign(b);
  }
  String(const std::string& s) : std::string(s) {}
};
struct SerialT {
  void begin(int) {}
  void setRxBufferSize(int) {}
  int available() { return 0; }
  int read() { return -1; }
  void println(const char* s) {
    puts(s);
    fflush(stdout);
  }
  template <class... A>
  void printf(const char* f, A... a) {
    ::printf(f, a...);
    fflush(stdout);
  }
};
extern SerialT Serial;
// Dây UART từ Nano: Nano giả trong main.cpp gọi feed(), firmware đọc bằng available() và read()
#define SERIAL_8N1 0
struct UartT {
  std::mutex m;
  std::string waiting;
  void begin(int, int, int, int) {}
  void feed(const std::string& text) {
    std::lock_guard l(m);
    waiting += text;
  }
  int available() {
    std::lock_guard l(m);
    return waiting.size();
  }
  int read() {
    std::lock_guard l(m);
    if (waiting.empty()) return -1;
    char first = waiting[0];
    waiting.erase(0, 1);
    return (uint8_t)first;
  }
};
extern UartT Serial1;
// Khởi động lại: chạy lại chính chương trình này từ đầu. Flash nằm trên đĩa nên còn nguyên.
struct EspT {
  void restart() {
    unsetenv("SETUP");
    execl("/proc/self/exe", "may-ao", nullptr);
  }
};
inline EspT ESP;
struct Print {
  virtual size_t write(uint8_t) = 0;
  virtual size_t write(const uint8_t* b, size_t n) {
    for (size_t i = 0; i < n; i++) write(b[i]);
    return n;
  }
};
struct Stream : Print {
  virtual int available() = 0;
  virtual int read() = 0;
  virtual int peek() = 0;
  virtual void flush() = 0;
};
// FreeRTOS
typedef void* TaskHandle_t;
struct Q {
  std::mutex m;
  std::condition_variable c;
  std::string d;
  bool full = false;
  size_t n;
};
typedef Q* QueueHandle_t;
#define portMAX_DELAY 0xffffffff
#define pdMS_TO_TICKS(x) (x)
inline void vTaskDelay(int ms) { delay(ms); }
inline void vTaskDelete(TaskHandle_t) {}
inline QueueHandle_t xQueueCreate(int, size_t n) {
  auto q = new Q;
  q->n = n;
  return q;
}
inline int xQueueSend(Q* q, const void* p, int) {
  std::lock_guard l(q->m);
  if (q->full) return 0;
  q->d.assign((char*)p, q->n);
  q->full = true;
  q->c.notify_one();
  return 1;
}
inline int xQueueReceive(Q* q, void* p, uint32_t ms) {
  std::unique_lock l(q->m);
  std::chrono::duration<double, std::milli> limit(ms / clockSpeed());
  if (!q->c.wait_for(l, limit, [&] { return q->full; })) return 0;
  memcpy(p, q->d.data(), q->n);
  q->full = false;
  return 1;
}
inline int xTaskCreatePinnedToCore(void (*f)(void*), const char*, int, void* a, int, void*, int) {
  std::thread(f, a).detach();
  return 1;
}
typedef std::mutex* SemaphoreHandle_t;
typedef int portMUX_TYPE;
#define portMUX_INITIALIZER_UNLOCKED 0
#define portENTER_CRITICAL(x)
#define portEXIT_CRITICAL(x)
inline SemaphoreHandle_t xSemaphoreCreateMutex() { return new std::mutex; }
inline void xSemaphoreTake(SemaphoreHandle_t m, uint32_t) { m->lock(); }
inline void xSemaphoreGive(SemaphoreHandle_t m) { m->unlock(); }
inline void setCpuFrequencyMhz(int f) {
  printf("CPU %d MHz\n", f);
  fflush(stdout);
}
inline void configTime(int, int, const char*) {}
