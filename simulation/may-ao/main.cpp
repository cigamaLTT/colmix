// ESP32 ảo: chạy đúng file wokwi/sketch.ino trên máy tính.
// Chân cắm, cảm biến, LCD, Wi-Fi và FreeRTOS được giả lập trong thư mục phan-cung-gia.
#include <iostream>
#include <sstream>

#include "Arduino.h"
#include "WiFi.h"

volatile int pinv[64];       // mức điện của từng chân
float cm[3] = {5, 5, 5};     // khoảng cách ba cảm biến siêu âm đo được
bool wifiUp = true;
std::string screen[4];       // bốn dòng LCD
SerialT Serial;
WiFiT WiFi;

#include "build/sketch.ino"

// Bơm hút màu ra thì mặt màu tụt xuống, xa cảm biến hơn. Cùng tốc độ bơm như simulatedTray():
// PWM 255 là 10 gam/giây. Cạn từ 3 cm xuống 20 cm là 100%.
void drainBottles() {
  const float CM_PER_GRAM = 17 / (100 * GRAM_PER_PERCENT);
  uint32_t last = millis();
  for (;;) {
    delay(50);
    float seconds = (millis() - last) / 1000.0;
    last = millis();
    for (int i = 0; i < 3; i++) {
      if (pinv[CLOG_SWITCH] || cm[i] >= 20) continue;
      cm[i] += pinv[PUMP_PIN[i]] / 255.0 * 10 * seconds * CM_PER_GRAM;
    }
  }
}

const char *HELP =
    "\nGõ lệnh rồi Enter:\n"
    "  nghet 1     ống bị nghẹt        nghet 0     hết nghẹt\n"
    "  vang 19     vàng gần cạn        vang 5      vàng gần đầy (cũng có: troi, hong)\n"
    "  wifi 0      rút mạng            wifi 1      có mạng lại\n"
    "  Ctrl+C      tắt máy\n";

int main() {
  for (int button : {13, 14, 4}) pinv[button] = HIGH;  // nút không bấm
  setup();
  std::thread([] {
    for (;;) loop();
  }).detach();

  std::thread(drainBottles).detach();

  puts(HELP);
  std::string line, name;
  while (std::getline(std::cin, line)) {
    std::istringstream words(line);
    float value = 0;
    if (!(words >> name)) continue;
    if (!(words >> value)) puts(HELP);
    else if (name == "nghet") pinv[CLOG_SWITCH] = value;
    else if (name == "troi") cm[0] = value;
    else if (name == "hong") cm[1] = value;
    else if (name == "vang") cm[2] = value;
    else if (name == "wifi") wifiUp = value;
    else puts(HELP);
  }
  for (;;) delay(1000);
}
