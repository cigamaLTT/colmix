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

const char *HELP =
    "\nGõ lệnh rồi Enter:\n"
    "  nghet 1     ống bị nghẹt        nghet 0     hết nghẹt\n"
    "  cay 19      xanh cây gần cạn    cay 5       xanh cây gần đầy (cũng có: troi, da)\n"
    "  wifi 0      rút mạng            wifi 1      có mạng lại\n"
    "  Ctrl+C      tắt máy\n";

int main() {
  for (int button : {13, 14, 4}) pinv[button] = HIGH;  // nút không bấm
  setup();
  std::thread([] {
    for (;;) loop();
  }).detach();

  puts(HELP);
  std::string line, name;
  while (std::getline(std::cin, line)) {
    std::istringstream words(line);
    float value = 0;
    if (!(words >> name)) continue;
    if (!(words >> value)) puts(HELP);
    else if (name == "nghet") pinv[CLOG_SWITCH] = value;
    else if (name == "troi") cm[0] = value;
    else if (name == "da") cm[1] = value;
    else if (name == "cay") cm[2] = value;
    else if (name == "wifi") wifiUp = value;
    else puts(HELP);
  }
  for (;;) delay(1000);
}
