// ESP32 ảo: chạy đúng file esp32/sketch.ino trên máy tính. Mỗi tiến trình là một máy.
//   NVS=thư mục    nơi giữ "flash" của máy này. Có sẵn file cai-dat.json trong đó thì lấy làm mã cài đặt
//   SETUP=...      hoặc đưa thẳng mã cài đặt. Chỉ cần một lần, sau đó đã nằm trong flash
//   TRANG_CAI_DAT=8104   chưa có mã thì mở trang cài đặt của máy ở cổng này
// Chân cắm, cảm biến, LCD, Wi-Fi và FreeRTOS được giả lập trong thư mục phan-cung-gia.
// Đang chạy mà muốn tạo sự cố: gõ lệnh vào bàn phím, hoặc từ chỗ khác chạy "may-ao nghet 1" với cùng NVS.
#include <sys/stat.h>

#include <filesystem>
#include <fstream>
#include <iostream>
#include <sstream>

#include "Arduino.h"
#include "WiFi.h"

volatile int pinv[64];       // mức điện của từng chân
volatile int hx711Value = 0; // số thô của cân khi bàn cân trống
float cm[3] = {5, 5, 5};     // khoảng cách ba cảm biến siêu âm đo được
bool wifiUp = true;
bool wifiHang = false;
std::string screen[4];       // bốn dòng LCD
SerialT Serial;
WiFiT WiFi;

#include "../esp32/sketch.ino"

// Bơm hút màu ra thì mặt màu tụt xuống, xa cảm biến hơn. Cùng tốc độ bơm như simulatedTray():
// PWM 255 là 10 gam/giây. Cạn từ 3 cm xuống 20 cm là 100%.
void drainBottles() {
  const float CM_PER_GRAM = 17 / (100 * DEFAULT_CALIBRATION.gramPerPercent[0]);
  uint32_t last = millis();
  for (;;) {
    delay(50);
    float seconds = (millis() - last) / 1000.0;
    last = millis();
    for (int i = 0; i < 3; i++) {
      if (pinv[CLOG_SWITCH] || cm[i] >= 20 || cm[i] == 0) continue;
      cm[i] += pinv[PUMP_PIN[i]] / 255.0 * 10 * simFlow * seconds * CM_PER_GRAM;
    }
  }
}

const char *HELP =
    "\nGõ lệnh rồi Enter:\n"
    "  nghet 1     ống bị nghẹt        nghet 0     hết nghẹt\n"
    "  vang 19     vàng gần cạn        vang 5      vàng gần đầy (cũng có: xanh, hong)\n"
    "  vang 0      đứt dây cảm biến ngăn vàng\n"
    "  wifi 0      rút mạng            wifi 1      có mạng lại\n"
    "  bom 1.6     bơm chảy mạnh hơn   bom 1       bình thường\n"
    "  khay 1      nhấc khay ra        khay 0      đổ màu trong khay đi\n"
    "  can 500     đặt quả cân 500 g   can 0       lấy ra\n"
    "  lech 9000   cân lệch gốc        lech 0      hết lệch\n"
    "  treo 1      mạng treo           treo 0      hết treo\n"
    "  nut 13      bấm nút Chọn màu    nut 14      nút Bắt đầu      nut 4   nút Dừng\n";

void readCommands(std::istream& input) {
  std::string line, name;
  while (std::getline(input, line)) {
    std::istringstream words(line);
    float value = 0;
    if (!(words >> name)) continue;
    if (!(words >> value)) puts(HELP);
    else if (name == "nghet") pinv[CLOG_SWITCH] = value;
    else if (name == "xanh") cm[0] = value;
    else if (name == "hong") cm[1] = value;
    else if (name == "vang") cm[2] = value;
    else if (name == "wifi") wifiUp = value;
    else if (name == "khay") value ? moveSimTray("lift") : moveSimTray("pour");
    else if (name == "bom") simFlow = value;
    else if (name == "can") simWeight = value;
    else if (name == "lech") hx711Value = value;
    else if (name == "treo") wifiHang = value;
    else if (name == "nut") {
      pinv[(int)value] = LOW;
      delay(200);
      pinv[(int)value] = HIGH;
    } else puts(HELP);
  }
}

int main(int argc, char** argv) {
  const std::string flash = getenv("NVS"), pipe = flash + "/lenh", setupFile = flash + "/cai-dat.json";
  if (argc == 3) {  // "may-ao nghet 1": chuyển lệnh cho máy đang chạy rồi thoát
    std::ofstream(pipe) << argv[1] << ' ' << argv[2] << '\n';
    return 0;
  }
  std::filesystem::create_directories(flash);
  if (std::ifstream file(setupFile); file) {
    std::stringstream json;
    json << file.rdbuf();
    if (saveSetup(json.str().c_str())) std::filesystem::remove(setupFile);
  }
  for (int button : {13, 14, 4}) pinv[button] = HIGH;  // nút không bấm
  if (const char *json = getenv("SETUP")) {
    if (!saveSetup(json)) {
      puts("Mã cài đặt không đúng");
      return 1;
    }
  }
  if (getenv("GIU_NUT")) pinv[13] = LOW;   // giữ nút Chọn màu lúc cắm điện, để vào trang cài đặt
  if (getenv("MAT_MANG")) wifiUp = false;  // bật máy lên khi đang mất mạng
  setup();
  pinv[13] = HIGH;
  std::thread([] {
    for (;;) loop();
  }).detach();

  std::thread(drainBottles).detach();

  puts(HELP);
  mkfifo(pipe.c_str(), 0600);
  std::thread([pipe] {
    for (;;) {
      std::ifstream input(pipe);  // chờ ở đây đến khi có người gửi lệnh
      readCommands(input);
    }
  }).detach();
  readCommands(std::cin);
  for (;;) delay(1000);
}
