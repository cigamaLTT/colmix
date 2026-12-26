// ESP32 ảo: chạy đúng file esp32/sketch.ino trên máy tính. Mỗi tiến trình là một máy.
//   NVS=thư mục    nơi giữ "flash" của máy này. Có sẵn file cai-dat.json trong đó thì lấy làm mã cài đặt
//   SETUP=...      hoặc đưa thẳng mã cài đặt. Chỉ cần một lần, sau đó đã nằm trong flash
//   TRANG_CAI_DAT=8104   chưa có mã thì mở trang cài đặt của máy ở cổng này
// Nano, cân, cảm biến, bơm, Wi-Fi và FreeRTOS được giả lập ở đây và trong thư mục phan-cung-gia.
// Đang chạy mà muốn tạo sự cố: gõ lệnh vào bàn phím, hoặc từ chỗ khác chạy "may-ao nghet 1" với cùng NVS.
#include <sys/stat.h>

#include <filesystem>
#include <fstream>
#include <iostream>
#include <sstream>

#include "Arduino.h"
#include "WiFi.h"

volatile int pinv[64];        // mức điện của từng chân ESP32
volatile int scaleOffset = 0; // số thô của cân khi bàn cân trống
float cm[3] = {5, 5, 5};      // khoảng cách ba cảm biến siêu âm đo được
bool wifiUp = true;
bool wifiHang = false;
bool clogged = false;         // ống bị nghẹt
bool nanoUp = true;           // dây từ Nano sang ESP32 còn nối
bool noisy = false;           // dây đó bị nhiễu: cứ ba dòng thì hỏng một
float pumpPower = 1;          // bơm chảy mạnh gấp mấy lần bình thường
bool trayAway = false;        // khay đang được nhấc ra
bool trayPoured = false;      // vừa đổ màu trong khay đi
float trayGram = getenv("KHAY") ? atof(getenv("KHAY")) : 300;  // khay rỗng nặng bao nhiêu
float extraGram = 0;          // quả cân mẫu đang đặt trên bàn cân
SerialT Serial;
UartT Serial1;
WiFiT WiFi;

// Thay tay người, theo lệnh "tray" từ web hoặc gõ vào đây. Nó chỉ đổi số trên cân, máy vẫn phải tự đọc cân để biết.
void moveSimTray(const char* step) {
  if (strcmp(step, "lift") == 0) trayAway = true;
  if (strcmp(step, "pour") == 0) trayPoured = true;
  if (strcmp(step, "place") == 0) trayAway = false;
  if (strcmp(step, "weight") == 0) extraGram = 500;
  if (strcmp(step, "unweight") == 0) extraGram = 0;
}

#include "../esp32/sketch.ino"

// Bơm, chai màu và khay giả, chạy thêm "seconds" giây. Trả về số gam đang nằm trên cân.
// Dòng chảy tăng giảm từ từ, nên tắt bơm rồi màu vẫn chảy thêm một chút như thật. PWM 255 là 3 gam/giây, gần với bơm nhu động nhỏ.
// Màu chảy ra bao nhiêu thì mặt màu trong chai tụt bấy nhiêu: từ 3 cm (đầy) xuống 20 cm là 100%.
float runPumps(float seconds) {
  const float CM_PER_GRAM = 17 / (100 * DEFAULT_CALIBRATION.gramPerPercent[0]);
  static float paint = 0, flow[3] = {0, 0, 0};
  bool awake = pinv[DRIVER_SLEEP] == HIGH;  // quên đánh thức driver thì bơm không quay
  for (int i = 0; i < 3; i++) {
    bool running = awake && !clogged && cm[i] < 20;
    int power = pinv[PUMP_PIN[i]];
    if (power < 128) power = 0;  // bơm thật của nhóm không đủ lực quay ở công suất thấp, chỉ rít
    float target = running ? power / 255.0 * 3 * pumpPower : 0;
    flow[i] += (target - flow[i]) * min(1.0f, seconds / 0.3f);
    if (!trayAway) paint += flow[i] * seconds;
    if (cm[i] != 0) cm[i] += flow[i] * seconds * CM_PER_GRAM;
  }
  if (trayPoured) paint = 0;
  trayPoured = false;
  return extraGram + (trayAway ? 0 : trayGram + paint);
}

// Nano giả: cùng định dạng với nano/nano.ino, 10 dòng/giây như HX711 thật.
void runNano() {
  uint32_t last = millis(), lastSent = 0;
  int sensor = 0, count = 0;
  for (;;) {
    delay(10);
    uint32_t now = millis();
    float gram = runPumps((now - last) / 1000.0);
    last = now;
    if (now - lastSent < 100) continue;
    lastSent = now;
    char line[40];
    snprintf(line, sizeof(line), "%ld %d %d", lround(scaleOffset + gram * DEFAULT_CALIBRATION.scalePerGram), sensor, (int)(cm[sensor] * 58));
    sensor = (sensor + 1) % 3;
    int check = 0;
    for (const char* c = line; *c; c++) check ^= *c;
    char tail[8];
    snprintf(tail, sizeof(tail), "*%02X\n", check);
    if (noisy && ++count % 3 == 0) line[0] = '9';  // số cân vọt lên, chỉ mã kiểm tra mới phát hiện được
    static bool wasUp = true;
    if (nanoUp) Serial1.feed(std::string(line) + tail);
    else if (wasUp) Serial1.feed("-1 0 99*2C\n");  // Nano thật gửi đúng dòng này lúc cân bị ngắt giữa chừng
    wasUp = nanoUp;
  }
}

const char *HELP =
    "\nGõ lệnh rồi Enter:\n"
    "  nghet 1     ống bị nghẹt        nghet 0     hết nghẹt\n"
    "  vang 19     vàng gần cạn        vang 5      vàng gần đầy (cũng có: xanh, hong)\n"
    "  vang 0      đứt dây cảm biến ngăn vàng\n"
    "  nano 0      tuột dây từ Nano    nano 1      cắm lại\n"
    "  nhieu 1     dây từ Nano nhiễu   nhieu 0     hết nhiễu\n"
    "  driver 1    driver báo quá tải  driver 0    hết quá tải\n"
    "  wifi 0      rút mạng            wifi 1      có mạng lại\n"
    "  bom 1.6     bơm chảy mạnh hơn   bom 1       bình thường\n"
    "  khay 1      nhấc khay ra        khay 0      đổ màu trong khay đi\n"
    "  can 500     đặt quả cân 500 g   can 0       lấy ra\n"
    "  lech 900000 cân lệch gốc 900 g  lech 0      hết lệch\n"
    "  treo 1      mạng treo           treo 0      hết treo\n"
    "  boot 4      giữ nút BOOT trên board 4 giây rồi thả\n";

void readCommands(std::istream& input) {
  std::string line, name;
  while (std::getline(input, line)) {
    std::istringstream words(line);
    float value = 0;
    if (!(words >> name)) continue;
    if (!(words >> value)) puts(HELP);
    else if (name == "nghet") clogged = value;
    else if (name == "xanh") cm[0] = value;
    else if (name == "hong") cm[1] = value;
    else if (name == "vang") cm[2] = value;
    else if (name == "wifi") wifiUp = value;
    else if (name == "khay") value ? moveSimTray("lift") : moveSimTray("pour");
    else if (name == "bom") pumpPower = value;
    else if (name == "can") extraGram = value;
    else if (name == "lech") scaleOffset = value;
    else if (name == "treo") wifiHang = value;
    else if (name == "nano") nanoUp = value;
    else if (name == "nhieu") noisy = value;
    else if (name == "driver") pinv[DRIVER_FAULT] = value ? LOW : HIGH;
    else if (name == "boot") {
      pinv[BOOT_BUTTON] = LOW;
      delay(value * 1000);
      pinv[BOOT_BUTTON] = HIGH;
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
  pinv[BOOT_BUTTON] = pinv[DRIVER_FAULT] = HIGH;  // nút không bấm, driver không báo lỗi
  if (const char *json = getenv("SETUP")) {
    if (!saveSetup(json)) {
      puts("Mã cài đặt không đúng");
      return 1;
    }
  }
  if (getenv("MAT_MANG")) wifiUp = false;  // bật máy lên khi đang mất mạng
  setup();
  std::thread([] {
    for (;;) loop();
  }).detach();

  std::thread(runNano).detach();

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
