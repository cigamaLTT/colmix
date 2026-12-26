/*
  COLMIX - bài thử mạch cho ESP32, dùng lúc vừa ráp xong. Không cần Wi-Fi, server hay hiệu chuẩn.
  Nano phải nạp simulation/nano/nano.ino trước. Mở Serial Monitor 115200, gõ lệnh rồi Enter:

    ?              danh sách lệnh
    so             xem số từ Nano liên tục, Enter để dừng
    goc            lấy mốc 0 lúc bàn cân trống
    can 500        đang đặt vật nặng 500 g, tính ra số thô cho mỗi gam
    bom 1 255 3    chạy bơm 1 (C), 2 (M) hoặc 3 (Y) ở PWM 255 trong 3 giây
    khuay 3        chạy motor khuấy 3 giây
    do 1           đo bơm 1 ra bao nhiêu gam mỗi giây, ở tốc độ nhanh và chậm của firmware
    lap 1 100      bật tắt bơm 1 một trăm lần lúc đang phát Wi-Fi, xem ESP32 có tự reset không

  Động cơ đang chạy mà gõ phím bất kỳ rồi Enter là dừng. Mỗi lần chạy tối đa 30 giây.
  Chân phải giống simulation/esp32/sketch.ino, và phan-cung/mach/ve_mach.py kiểm tra việc đó.
*/
#include <Preferences.h>
#include <WiFi.h>
#include <esp_mac.h>
#include <esp_system.h>

const int PUMP_PIN[3] = {25, 32, 33};
const int STIR_PIN = 27;
const int DRIVER_SLEEP = 26;
const int DRIVER_FAULT = 13;
const int NANO_RX = 16;
const int NANO_BAUD = 38400;
const int FAST_SPEED = 255;
const int SLOW_SPEED = 100;
const float NO_FLOW_SECONDS = 6;  // firmware báo nghẹt khi ngần này giây mà cân không tăng quá 1 g

long raw = 0;                  // số thô của cân
long echo[3] = {-1, -1, -1};   // µs dội về của ba siêu âm, -1 là chưa nhận được
uint32_t lastFrameAt = 0;
uint32_t goodFrames = 0, badFrames = 0;
float zero = 0, perGram = 0;   // perGram bằng 0 là chưa cân chỉnh
volatile uint32_t faultPulses = 0;
Preferences flash;

void IRAM_ATTR onFault() { faultPulses = faultPulses + 1; }

// ---------- Số từ Nano, định dạng xem simulation/nano/nano.ino ----------
bool readFrame(const char *line) {
  const char *star = strchr(line, '*');
  if (!star) return false;
  uint8_t check = 0;
  for (const char *c = line; c < star; c++) check ^= *c;
  unsigned given;
  long newRaw, newEcho;
  int sensor;
  if (sscanf(star + 1, "%2x", &given) != 1 || given != check) return false;
  if (sscanf(line, "%ld %d %ld", &newRaw, &sensor, &newEcho) != 3 || sensor < 0 || sensor > 2 || newRaw == -1) return false;
  raw = newRaw;
  echo[sensor] = newEcho;
  return true;
}

void readNano() {
  static char line[40];
  static size_t length = 0;
  while (Serial1.available()) {
    char letter = Serial1.read();
    if (letter != '\n') {
      if (length < sizeof(line) - 1) line[length++] = letter;
      continue;
    }
    line[length] = '\0';
    length = 0;
    if (readFrame(line)) {
      goodFrames++;
      lastFrameAt = millis();
    } else {
      badFrames++;
    }
  }
}

bool nanoAlive() { return goodFrames > 0 && millis() - lastFrameAt < 500; }
float gram() { return (raw - zero) / perGram; }

// ---------- Gõ lệnh ----------
char typed[40];
size_t typedLength = 0;

// true khi vừa gõ xong một dòng, dòng đó nằm trong typed
bool readTyped() {
  while (Serial.available()) {
    char letter = Serial.read();
    if (letter == '\r') continue;
    if (letter == '\n') {
      typed[typedLength] = '\0';
      typedLength = 0;
      return true;
    }
    if (typedLength < sizeof(typed) - 1) typed[typedLength++] = letter;
  }
  return false;
}

bool stopped() {
  Serial.println("Đã dừng.");
  return false;
}

// Chờ mà vẫn đọc Nano. false là có người gõ Enter.
bool waitSeconds(float seconds) {
  uint32_t start = millis();
  while (millis() - start < seconds * 1000) {
    readNano();
    if (readTyped()) return stopped();
    delay(5);
  }
  return true;
}

// Trung bình số thô trong một giây. false là không có số từ Nano, hoặc có người gõ Enter.
bool averageRaw(float &average) {
  uint32_t start = millis(), seen = goodFrames;
  double total = 0;
  int count = 0;
  while (millis() - start < 1000) {
    readNano();
    if (readTyped()) return stopped();
    if (goodFrames != seen) {
      seen = goodFrames;
      total += raw;
      count++;
    }
    delay(5);
  }
  if (count < 3) {
    Serial.println("Không có số từ Nano. Xem dây D10 -> 1k -> IO16, con 2k xuống GND, và GND chung.");
    return false;
  }
  average = total / count;
  return true;
}

// ---------- Động cơ ----------
void allOff() {
  for (int pin : PUMP_PIN) analogWrite(pin, 0);
  digitalWrite(STIR_PIN, LOW);
  digitalWrite(DRIVER_SLEEP, LOW);
}

// Chạy một động cơ. false là phải dừng sớm: có người gõ Enter, hoặc driver báo quá tải liền 0,3 giây.
bool runMotor(int pin, int speed, float seconds) {
  uint32_t start = millis(), lastGood = millis(), seen = faultPulses;
  bool ok = true;
  digitalWrite(DRIVER_SLEEP, HIGH);
  if (pin == STIR_PIN) digitalWrite(pin, HIGH);
  else analogWrite(pin, speed);
  while (ok && millis() - start < seconds * 1000) {
    delay(10);
    readNano();
    // Giây đầu dòng vọt lên cao là bình thường, không tính là quá tải
    if (millis() - start < 1000 || (faultPulses == seen && digitalRead(DRIVER_FAULT) == HIGH)) lastGood = millis();
    seen = faultPulses;
    if (millis() - lastGood > 300) {
      Serial.println("DRIVER BÁO QUÁ TẢI, đã tắt. Động cơ kẹt, dây chạm nhau, hoặc chân ULT nối sai.");
      ok = false;
    }
    if (readTyped()) {
      ok = stopped();
    }
  }
  allOff();
  return ok;
}

// ---------- Từng bài thử ----------
void showNumbers() {
  if (!nanoAlive()) {
    Serial.printf("Không có số từ Nano (đúng %lu dòng, hỏng %lu dòng)\n", (unsigned long)goodFrames, (unsigned long)badFrames);
    return;
  }
  Serial.printf("cân %ld", raw);
  if (perGram != 0) Serial.printf(" = %.1f g", gram());
  for (int i = 0; i < 3; i++) {
    if (echo[i] > 0) Serial.printf(" | siêu âm %d: %.1f cm", i + 1, echo[i] / 58.0);
    else Serial.printf(" | siêu âm %d: KHÔNG CÓ SÓNG", i + 1);
  }
  Serial.printf(" | dòng hỏng %lu\n", (unsigned long)badFrames);
}

void watchNumbers() {
  Serial.println("Đặt vật lên cân, đưa tay lại gần từng siêu âm. Enter để dừng.");
  do showNumbers();
  while (waitSeconds(1));
}

void setZero() {
  float average;
  if (!averageRaw(average)) return;
  zero = average;
  Serial.printf("Mốc 0 là %.0f. Đặt một vật đã biết nặng bao nhiêu rồi gõ: can <số gam>\n", zero);
}

void setKnown(float grams) {
  float average;
  if (!(grams >= 50 && grams <= 5000)) {
    Serial.println("Cần vật từ 50 đến 5000 g, ví dụ: can 500");
    return;
  }
  if (!averageRaw(average)) return;
  float change = average - zero;
  if (fabs(change) < grams * 20) {
    Serial.println("Cân gần như không đổi số. Xem lại 4 dây load cell, và đã gõ goc lúc cân trống chưa.");
    return;
  }
  perGram = change / grams;
  Serial.printf("Mỗi gam là %.1f đơn vị%s\n", perGram, perGram < 0 ? " (A+ và A- ngược nhau, vẫn dùng được)" : "");
}

// Bơm rồi chờ cân đứng yên. Trả về gam mỗi giây, hoặc -1 nếu không đo được.
float measurePump(int pump, int speed, float seconds) {
  float before, after;
  if (!averageRaw(before)) return -1;
  Serial.printf("Bơm %d, PWM %d, %.0f giây...\n", pump, speed, seconds);
  if (!runMotor(PUMP_PIN[pump - 1], speed, seconds)) return -1;
  if (!waitSeconds(2) || !averageRaw(after)) return -1;
  float grams = (after - before) / perGram;
  Serial.printf("  được %.2f g, tức %.2f g/giây\n", grams, grams / seconds);
  return grams / seconds;
}

void measure(int pump) {
  if (perGram == 0) {
    Serial.println("Chưa cân chỉnh. Gõ goc lúc cân trống, rồi can <số gam>.");
    return;
  }
  Serial.println("Đặt cốc lên cân. Nên chạy bơm vài giây trước cho nước đầy ống.");
  float fast = measurePump(pump, FAST_SPEED, 5);
  if (fast < 0) return;
  float slow = measurePump(pump, SLOW_SPEED, 10);
  if (slow < 0) return;
  if (slow < 0.02) {
    Serial.println("KẾT LUẬN: tốc độ chậm không đẩy được nước. Phải tăng SLOW_SPEED.");
    return;
  }
  Serial.printf("KẾT LUẬN: bơm chậm mất %.1f giây cho 1 g, firmware báo nghẹt sau %.0f giây.\n", 1 / slow, NO_FLOW_SECONDS);
  Serial.println(1 / slow > NO_FLOW_SECONDS / 2 ? "  Quá sát, sẽ báo nghẹt nhầm. Phải tăng SLOW_SPEED hoặc NO_FLOW_MS." : "  Ổn.");
  Serial.println("Chép hai số g/giây lại để chỉnh firmware.");
}

const char *resetReason() {
  switch (esp_reset_reason()) {
    case ESP_RST_POWERON: return "vừa cấp điện, hoặc bấm nút EN";
    case ESP_RST_BROWNOUT: return "SỤT NGUỒN (brownout)";
    case ESP_RST_PANIC: return "lỗi chương trình";
    case ESP_RST_INT_WDT:
    case ESP_RST_TASK_WDT:
    case ESP_RST_WDT: return "chương trình bị treo (watchdog)";
    case ESP_RST_SW: return "chương trình tự khởi động lại";
    default: return "không rõ";
  }
}

// Ghi số lần đã làm vào flash, để nếu ESP32 reset thì lúc bật lại vẫn biết.
void repeatPump(int pump, int times) {
  Serial.printf("Bật tắt bơm %d, %d lần, mỗi lần 1 giây. Wi-Fi đang phát.\n", pump, times);
  WiFi.softAP("COLMIX-THU", "12345678");
  bool ok = true;
  for (int i = 1; ok && i <= times; i++) {
    flash.putInt("lap", i);
    ok = runMotor(PUMP_PIN[pump - 1], FAST_SPEED, 1) && waitSeconds(0.5);
    if (i % 10 == 0) Serial.printf("  %d lần, số từ Nano hỏng %lu dòng\n", i, (unsigned long)badFrames);
  }
  WiFi.softAPdisconnect(true);
  flash.remove("lap");
  Serial.println(ok ? "ĐẠT: ESP32 không reset lần nào." : "Dừng giữa chừng.");
}

void help() {
  Serial.println("Lệnh: so | goc | can 500 | bom 1 255 3 | khuay 3 | do 1 | lap 1 100. Enter để dừng động cơ.");
}

void run() {
  char name[10] = "";
  float a = 0, b = 0, c = 0;
  int count = sscanf(typed, "%9s %f %f %f", name, &a, &b, &c);
  bool isPump = a == 1 || a == 2 || a == 3;
  if (count < 1) return;
  if (strcmp(name, "so") == 0) watchNumbers();
  else if (strcmp(name, "goc") == 0) setZero();
  else if (strcmp(name, "can") == 0) setKnown(a);
  else if (strcmp(name, "do") == 0 && isPump) measure(a);
  else if (strcmp(name, "lap") == 0 && isPump) repeatPump(a, count > 2 ? constrain((int)b, 1, 1000) : 100);
  else if (strcmp(name, "bom") == 0 && isPump && count == 4 && b >= 0 && b <= 255 && c > 0) {
    if (runMotor(PUMP_PIN[(int)a - 1], b, min(c, 30.0f))) Serial.println("Xong.");
  } else if (strcmp(name, "khuay") == 0 && a > 0) {
    if (runMotor(STIR_PIN, 255, min(a, 30.0f))) Serial.println("Xong.");
  } else help();
}

void setup() {
  pinMode(DRIVER_SLEEP, OUTPUT);
  pinMode(STIR_PIN, OUTPUT);
  for (int pin : PUMP_PIN) pinMode(pin, OUTPUT);
  allOff();
  pinMode(DRIVER_FAULT, INPUT_PULLUP);
  attachInterrupt(digitalPinToInterrupt(DRIVER_FAULT), onFault, FALLING);
  Serial.begin(115200);
  Serial1.begin(NANO_BAUD, SERIAL_8N1, NANO_RX, -1);
  flash.begin("thu-mach");
  delay(1000);

  // Board đang có đọc ra MAC toàn số 0 (xem phan-cung/REPORT.txt). Đặt tạm một MAC trong RAM, KHÔNG ghi eFuse
  uint8_t mac[6] = {};
  esp_efuse_mac_get_default(mac);
  if (!(mac[0] | mac[1] | mac[2] | mac[3] | mac[4] | mac[5])) {
    const uint8_t temporary[6] = {0x02, 0x45, 0x53, 0x50, 0x32, 0x10};
    esp_base_mac_addr_set(temporary);
  }

  Serial.printf("\nBÀI THỬ MẠCH COLMIX. Lần bật này do: %s\n", resetReason());
  int interrupted = flash.getInt("lap", 0);
  if (interrupted > 0) {
    Serial.printf("KHÔNG ĐẠT: bài lap bị ngắt ở lần %d vì ESP32 khởi động lại.\n", interrupted);
    flash.remove("lap");
  }
  if (digitalRead(DRIVER_FAULT) == LOW) Serial.println("Chân ULT đang ở mức thấp: driver báo lỗi, hoặc nối nhầm chân.");
  waitSeconds(1);
  showNumbers();
  help();
}

void loop() {
  readNano();
  if (readTyped()) run();
  delay(5);
}
