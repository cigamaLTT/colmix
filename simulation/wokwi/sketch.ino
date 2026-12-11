/*
  COLMIX, MÁY PHA MÀU IoT - ESP32 (Arduino + FreeRTOS), bản mô phỏng Wokwi

  Quy trình một mẻ:
    kiểm tra mức màu -> trừ bì -> bơm C -> bơm M -> bơm Y -> khuấy -> xong
  Cân tự biết chưa có khay, khay trống, hay khay còn màu. Chỉ khay trống mới pha được.

  Có 3 task chạy song song, cộng với loop():
    controlTask  chạy quy trình pha, bật/tắt bơm        (ưu tiên cao nhất)
    sensorTask   đọc cân và 3 cảm biến mức màu
    mqttTask     giữ Wi-Fi/MQTT, nhận lệnh, gửi trạng thái
    loop()       nút bấm và LCD

  Thứ tự trong file:
    1. Cấu hình   2. Dữ liệu dùng chung   3. Cài đặt và kết quả trong flash
    4. Cảm biến   5. Điều khiển           6. Hiệu chuẩn
    7. Trang cài đặt lần đầu              8. MQTT
    9. Nút bấm và LCD                     10. setup() và loop()

  Phần chỉ có trong mô phỏng nằm trong #if MO_PHONG: cân, dòng chảy và tay người là giả lập.
*/
// 1: Wokwi và máy ảo, cân và dòng chảy là giả lập. 0: máy thật. Script biên dịch tự đặt cho đúng.
#ifndef MO_PHONG
#define MO_PHONG 1
#endif

const char *const FIRMWARE = "2.0";

#include <stdarg.h>
#include <WiFi.h>
#include <WiFiClientSecure.h>
#include <WebServer.h>
#include <PubSubClient.h>
#include <ArduinoJson.h>
#include <LiquidCrystal_I2C.h>
#include <Preferences.h>
#if !MO_PHONG
#include <esp_mac.h>
#endif
#include "kieu.h"

// ==================== 1. CẤU HÌNH ====================

// Wi-Fi, địa chỉ server, mã và khóa của máy không nằm trong code mà nằm trong flash, xem mục 3.

// Mảng 3 phần tử luôn theo thứ tự: C (xanh lơ), M (hồng), Y (vàng)
const int PUMP_PIN[3] = {25, 27, 32};
const int TRIG_PIN[3] = {16, 17, 18};
const int ECHO_PIN[3] = {34, 35, 36};
const int STIR_PIN = 33;
const int HX711_DATA = 19;
const int HX711_CLOCK = 23;
const int BUTTON_SELECT = 13;
const int BUTTON_START = 14;
const int BUTTON_STOP = 4;
const int CLOG_SWITCH = 39;  // chỉ có trong mô phỏng: gạt để giả lập nghẹt ống

// Bơm nhanh, gần đủ thì bơm chậm, rồi ngắt sớm một chút vì màu còn chảy thêm
const int FAST_SPEED = 255;  // PWM từ 0 đến 255
const int SLOW_SPEED = 100;
const float SLOW_WHEN_LEFT = 8;     // còn 8 gam thì bơm chậm
// Ngắt sớm bao nhiêu gam thì mỗi bơm một khác, máy tự học (xem learnStopEarly).
// Hai giới hạn này để một lần đo sai không làm hỏng các mẻ sau.
const float STOP_EARLY_MIN = 0.3;
const float STOP_EARLY_MAX = 3;

const float MIN_BATCH_GRAM = 30;     // nhỏ hơn thì sai số 0,2 gam là đáng kể
const float MAX_BATCH_GRAM = 300;    // khay chứa vừa

const uint32_t NO_FLOW_MS = 3000;   // bơm 3 giây mà cân không tăng -> báo lỗi
const uint32_t SETTLE_MS = 2000;    // chờ cân đứng yên
const uint32_t STIR_MS = 15000;

const float RESERVE_GRAM = 50;         // luôn chừa lại để ống không hút phải không khí
const float TRAY_MIN_GRAM = 100;       // cân nhẹ hơn mức này là không có khay
const float TRAY_DIRTY_GRAM = 3;       // nặng hơn khay rỗng quá mức này là còn màu

// Hệ số ban đầu, dùng khi máy chưa được hiệu chuẩn
const Calibration DEFAULT_CALIBRATION = {
  MO_PHONG,            // cân mô phỏng đúng sẵn, cân thật thì phải hiệu chuẩn
  0, 0.42,             // load cell 5 kg của Wokwi
  300,                 // khay của mô phỏng
  {7.8, 7.8, 7.8},     // ô 68 x 68 mm, cao 17 cm: đầy là khoảng 780 gam
  {1.2, 1.2, 1.2},     // 3,9 gam/giây x 0,3 giây
};

// Tiết kiệm điện: lúc rảnh thì đo và gửi thưa hơn
const uint32_t SEND_BUSY_MS = 500;
const uint32_t SEND_IDLE_MS = 5000;
const uint32_t SENSOR_BUSY_MS = 50;
const uint32_t SENSOR_IDLE_MS = 200;
const uint32_t LCD_OFF_MS = 60000;
const int CPU_BUSY_MHZ = 240;
const int CPU_IDLE_MHZ = 80;           // mức thấp nhất mà Wi-Fi vẫn chạy

// ==================== 2. DỮ LIỆU DÙNG CHUNG ====================

const Command PRESETS[] = {
  {"", "Do", {0, 112.5, 37.5}},
  {"", "Cam", {0, 45, 105}},
  {"", "Xanh la", {90, 0, 60}},
  {"", "Tim", {90, 60, 0}},
  {"", "Nau", {60, 52.5, 37.5}},
};
const int PRESET_COUNT = 5;
int selectedPreset = 0;

// "volatile" vì nhiều task cùng đọc/ghi các biến này
Command job = {};                     // mẻ đang pha, hoặc mẻ gần nhất
volatile bool busy = false;           // đang pha
volatile bool stopRequested = false;  // web vừa bấm Dừng
volatile bool mqttOnline = false;
const char *volatile state = "IDLE";
const char *volatile errorText = "";
volatile float pumped[3] = {0, 0, 0};  // số gam đã bơm
volatile float weight = 0;             // số cân đang đọc được
volatile float emptyWeight = 0;        // số cân lúc trừ bì
#if MO_PHONG
volatile bool simTrayAway = false;     // khay đang được nhấc ra
volatile bool simTrayPoured = false;   // vừa đổ màu trong khay đi
volatile float simWeight = 0;          // quả cân mẫu đang đặt trên bàn cân, gam
volatile float simFlow = 1;            // bơm chảy mạnh gấp mấy lần bình thường
#endif
Calibration calib = DEFAULT_CALIBRATION;
volatile bool configChanged = true;    // hệ số vừa đổi, cần báo cho server
const int SENSOR_BROKEN = -1;
volatile int level[3] = {0, 0, 0};     // mức màu còn lại, %, hoặc SENSOR_BROKEN
int pumpSpeed[3] = {0, 0, 0};

QueueHandle_t commandQueue;  // chuyển lệnh sang controlTask
SemaphoreHandle_t jobLock;   // giữ khi xem và đặt "busy"
WiFiClientSecure wifiClient;  // mã hóa TLS, và chỉ nối tới server có chứng chỉ do CA của ta ký
PubSubClient mqtt(wifiClient);
LiquidCrystal_I2C lcd(0x27, 20, 4);
Preferences flash;       // các mẻ chưa gửi được
Preferences setupFlash;  // cài đặt và hệ số hiệu chuẩn của máy

// Nhật ký: in ra Serial, đồng thời cất vào hàng chờ để mqttTask gửi lên web.
const int MAX_LOGS = 16;
char logs[MAX_LOGS][120];  // cũ nhất ở vị trí 0
int logCount = 0;
SemaphoreHandle_t logLock;

void logLine(const char *format, ...) {
  char text[100];
  va_list values;
  va_start(values, format);
  vsnprintf(text, sizeof(text), format, values);
  va_end(values);
  Serial.println(text);

  xSemaphoreTake(logLock, portMAX_DELAY);
  if (logCount == MAX_LOGS) {  // đầy thì bỏ dòng cũ nhất
    memmove(logs[0], logs[1], sizeof(logs[0]) * (MAX_LOGS - 1));
    logCount--;
  }
  snprintf(logs[logCount], sizeof(logs[0]), "[%.1f s] %s", millis() / 1000.0, text);
  logCount++;
  xSemaphoreGive(logLock);
}

// ==================== 3. CÀI ĐẶT VÀ KẾT QUẢ TRONG FLASH ====================

Setup config = {};
char setupText[2000];  // chỗ chứa một mã cài đặt, vì để trong ngăn xếp thì quá lớn

bool hasSetup() { return config.id[0] != '\0'; }

// Đọc "mã cài đặt" (một đoạn JSON lấy từ web). Thiếu một thứ thì không nhận.
bool parseSetup(const char *json, Setup &out) {
  JsonDocument doc;
  if (deserializeJson(doc, json)) return false;
  out = {};
  strlcpy(out.wifiName, doc["wifi"] | (MO_PHONG ? "Wokwi-GUEST" : ""), sizeof(out.wifiName));
  strlcpy(out.wifiPass, doc["wifiPass"] | "", sizeof(out.wifiPass));
  strlcpy(out.host, doc["host"] | "", sizeof(out.host));
  strlcpy(out.id, doc["id"] | "", sizeof(out.id));
  strlcpy(out.key, doc["key"] | "", sizeof(out.key));
  strlcpy(out.ca, doc["ca"] | "", sizeof(out.ca));
  out.port = doc["port"] | 0;
  return out.host[0] && out.port > 0 && out.id[0] && out.key[0] && out.ca[0];
}

// Kiểm tra rồi mới ghi, nên dán nhầm thì cài đặt cũ vẫn còn. Khởi động lại máy để dùng.
bool saveSetup(const char *json) {
  static Setup checked;  // static vì 1,4 KB là quá nhiều cho ngăn xếp
  if (!parseSetup(json, checked)) return false;
  setupFlash.begin("setup");
  return setupFlash.putString("json", json) > 0;
}

void loadSetup() {
  setupFlash.begin("setup");
  String json = setupFlash.getString("json", "");
  parseSetup(json.c_str(), config);
}

void loadCalibration() {
  Calibration saved;
  if (setupFlash.getBytes("calib", &saved, sizeof(saved)) == sizeof(saved)) calib = saved;
}

void saveCalibration() {
  setupFlash.putBytes("calib", &calib, sizeof(calib));
  configChanged = true;
}

// Topic của máy này, ví dụ topicOf("cmd") là "colmix/may-01/cmd"
String topicOf(const char *kind) {
  return String("colmix/") + config.id + "/" + kind;
}

// Mỗi mẻ được lưu lại cho đến khi server xác nhận đã nhận,
// nên mất mạng hay mất điện cũng không mất lịch sử.

// Mỗi mẻ một ô riêng trong flash, tên ô là "m0" đến "m39". Ghi một mẻ không đụng tới mẻ khác.
// Vùng NVS mặc định 20 KB chứa được khoảng 500 mục, mỗi mẻ tốn 6 mục.
const int MAX_RESULTS = 40;
Result results[MAX_RESULTS];
int currentSlot = -1;           // ô của mẻ đang pha
SemaphoreHandle_t resultLock;   // tránh hai task sửa danh sách cùng lúc

const char *slotName(int slot) {
  static char name[5];
  snprintf(name, sizeof(name), "m%d", slot);
  return name;
}

void loadResults() {
  flash.begin("results");
  for (int i = 0; i < MAX_RESULTS; i++) {
    // Đọc thiếu byte tức là ô trống, hoặc do bản firmware khác ghi
    if (flash.getBytes(slotName(i), &results[i], sizeof(Result)) != sizeof(Result)) results[i] = {};
  }
}

// Ô trống đầu tiên, hoặc -1 nếu đã đầy.
int freeSlot() {
  for (int i = 0; i < MAX_RESULTS; i++) {
    if (results[i].order == 0) return i;
  }
  return -1;
}

// Mẻ cũ nhất chưa được server xác nhận, trừ mẻ đang pha. Không có thì -1.
int oldestSlot() {
  int oldest = -1;
  for (int i = 0; i < MAX_RESULTS; i++) {
    if (results[i].order == 0 || i == currentSlot) continue;
    if (oldest < 0 || results[i].order < results[oldest].order) oldest = i;
  }
  return oldest;
}

bool writeSlot(int slot) {
  return flash.putBytes(slotName(slot), &results[slot], sizeof(Result)) == sizeof(Result);
}

Result makeResult(const char *resultState) {
  Result r = {};
  strlcpy(r.id, job.id, sizeof(r.id));
  strlcpy(r.name, job.name, sizeof(r.name));
  strlcpy(r.state, resultState, sizeof(r.state));
  strlcpy(r.error, errorText, sizeof(r.error));
  for (int i = 0; i < 3; i++) {
    r.pumped[i] = pumped[i];
    r.target[i] = job.target[i];
  }
  r.endedAt = time(nullptr);
  return r;
}

// Lúc bắt đầu mẻ, ghi sẵn kết quả "mất điện".
// Nếu mất điện thật thì bản ghi này còn lại trong flash và được gửi đi khi có điện.
// Trả về false nếu không ghi được: khi đó không pha, vì kết quả có thể bị mất.
bool saveJobStart() {
  xSemaphoreTake(resultLock, portMAX_DELAY);
  uint32_t last = 0;
  for (const Result &r : results) last = max(last, r.order);
  currentSlot = freeSlot();  // startJob đã kiểm tra là còn ô trống
  results[currentSlot] = makeResult("POWER_LOSS");
  results[currentSlot].order = last + 1;
  bool ok = writeSlot(currentSlot);
  xSemaphoreGive(resultLock);
  if (ok) logLine("Flash: ghi sẵn bản ghi mất điện");
  return ok;
}

// Mẻ kết thúc bình thường thì ghi đè bằng kết quả thật.
void saveJobEnd() {
  xSemaphoreTake(resultLock, portMAX_DELAY);
  uint32_t order = results[currentSlot].order;
  results[currentSlot] = makeResult(state);
  results[currentSlot].order = order;
  writeSlot(currentSlot);
  currentSlot = -1;
  busy = false;
  xSemaphoreGive(resultLock);
}

// ==================== 4. CẢM BIẾN ====================

portMUX_TYPE hx711Lock = portMUX_INITIALIZER_UNLOCKED;

// HX711 gửi số đo 24 bit qua 2 dây: mỗi xung clock lấy ra 1 bit.
int32_t readHx711() {
  int32_t value = 0;
  portENTER_CRITICAL(&hx711Lock);  // không để bị ngắt giữa chừng
  for (int i = 0; i < 24; i++) {
    digitalWrite(HX711_CLOCK, HIGH);
    delayMicroseconds(1);
    value = value * 2 + digitalRead(HX711_DATA);
    digitalWrite(HX711_CLOCK, LOW);
    delayMicroseconds(1);
  }
  // Xung thứ 25: báo HX711 chuẩn bị lần đo kế tiếp
  digitalWrite(HX711_CLOCK, HIGH);
  delayMicroseconds(1);
  digitalWrite(HX711_CLOCK, LOW);
  portEXIT_CRITICAL(&hx711Lock);

  if (value >= 0x800000) value -= 0x1000000;  // số âm dạng 24 bit
  return value;
}

#if MO_PHONG
// CHỈ CÓ TRONG MÔ PHỎNG: khối lượng khay cộng số gam màu đã chảy ra, tính từ tốc độ bơm.
// Dòng chảy tăng/giảm từ từ, nên tắt bơm rồi màu vẫn chảy thêm một chút như thật.
float simulatedTray(float seconds) {
  static float total = 0;
  static float flow[3] = {0, 0, 0};  // gam/giây
  bool clogged = digitalRead(CLOG_SWITCH);
  for (int i = 0; i < 3; i++) {
    float targetFlow = pumpSpeed[i] / 255.0 * 10 * simFlow;  // nhanh nhất 10 gam/giây
    if (clogged) targetFlow = 0;
    flow[i] += (targetFlow - flow[i]) * min(1.0f, seconds / 0.3f);
    if (!simTrayAway) total += flow[i] * seconds;
  }
  if (simTrayPoured) total = 0;
  simTrayPoured = false;
  return simWeight + (simTrayAway ? 0 : DEFAULT_CALIBRATION.trayGram + total);
}
#endif

volatile float scaleRaw = 0;  // số HX711 mới nhất, chưa đổi ra gam; dùng khi hiệu chuẩn

// Số gam trên cân.
float readScale(float seconds) {
  static float loadCell = 0;
  bool newData = digitalRead(HX711_DATA) == LOW;
  if (newData) loadCell = readHx711();
#if MO_PHONG
  // Cân của Wokwi không tự tăng khi bơm chạy, nên cộng thêm phần giả lập
  scaleRaw = loadCell + simulatedTray(seconds) * DEFAULT_CALIBRATION.scalePerGram;
#else
  scaleRaw = loadCell;
#endif
  return (scaleRaw - calib.scaleZero) / calib.scalePerGram;
}

// Mức màu còn lại (%). Cảm biến ở trên nhìn xuống: 3 cm là đầy, 20 cm là cạn.
// Đứt dây thì không có sóng dội về và pulseIn trả 0. Nếu cứ thế mà tính thì ra 0 cm, tức là "đầy".
int readLevel(int color) {
  static int failures[3] = {0, 0, 0};
  digitalWrite(TRIG_PIN[color], HIGH);
  delayMicroseconds(10);
  digitalWrite(TRIG_PIN[color], LOW);
  uint32_t echo = pulseIn(ECHO_PIN[color], HIGH, 30000);
  if (echo == 0) {
    failures[color]++;
    // Lỡ một hai lần là chuyện thường, giữ số cũ. Ba lần liền mới coi là hỏng
    return failures[color] < 3 ? level[color] : SENSOR_BROKEN;
  }
  failures[color] = 0;
  float cm = echo / 58.0;
  int percent = (20 - cm) / 17 * 100;
  return constrain(percent, 0, 100);
}

bool trayMissing() {
  return weight < TRAY_MIN_GRAM;
}

bool trayDirty() {
  return weight > calib.trayGram + TRAY_DIRTY_GRAM;
}

// Vừa nhấc khay ra thì mẻ trước coi như xong, màn hình về trạng thái chờ.
void checkTray() {
  static bool wasMissing = true;
  bool justLifted = trayMissing() && !wasMissing;
  wasMissing = trayMissing();
  if (!justLifted || busy) return;  // đang pha mà nhấc khay thì controlTask báo lỗi
  state = "IDLE";
  errorText = "";
  for (int i = 0; i < 3; i++) pumped[i] = 0;
}

void sensorTask(void *) {
  uint32_t lastRead = millis();
  int count = 0;
  int color = 0;
  for (;;) {
    uint32_t now = millis();
    weight = readScale((now - lastRead) / 1000.0);
    lastRead = now;
    checkTray();

    // Cứ 5 lần đọc cân thì đo mức 1 ô, lần lượt để sóng siêu âm không nhiễu nhau
    count++;
    if (count == 5) {
      count = 0;
      level[color] = readLevel(color);
      color = (color + 1) % 3;
    }
    vTaskDelay(pdMS_TO_TICKS(busy ? SENSOR_BUSY_MS : SENSOR_IDLE_MS));
  }
}

// ==================== 5. ĐIỀU KHIỂN ====================
// Các hàm trả về bool: true = làm tiếp, false = dừng mẻ (bấm Dừng hoặc có lỗi).

const char *const PUMP_STATE[3] = {"PUMP_C", "PUMP_M", "PUMP_Y"};
const char *const LOW_ERROR[3] = {"Thieu xanh lo", "Thieu mau hong", "Thieu mau vang"};
const char *const SENSOR_ERROR[3] = {"Loi cam bien C", "Loi cam bien M", "Loi cam bien Y"};
const char *PAINT_NAME[3] = {"xanh lơ", "hồng", "vàng"};

void setPump(int color, int speed) {
  pumpSpeed[color] = speed;
  analogWrite(PUMP_PIN[color], speed);
}

void allMotorsOff() {
  for (int i = 0; i < 3; i++) setPump(i, 0);
  digitalWrite(STIR_PIN, LOW);
}

bool stopPressed() {
  return stopRequested || digitalRead(BUTTON_STOP) == LOW;
}

// Phải dừng mẻ ngay: bấm Dừng, hoặc khay bị nhấc ra (bơm tiếp là đổ ra bàn).
bool mustStop() {
  if (trayMissing()) errorText = "Khay bi nhac ra";
  return trayMissing() || stopPressed();
}

// Chờ, nhưng phải dừng thì thoát ngay.
bool waitMs(uint32_t duration) {
  uint32_t start = millis();
  while (millis() - start < duration) {
    if (mustStop()) return false;
    vTaskDelay(pdMS_TO_TICKS(20));
  }
  return true;
}

bool checkLevels() {
  if (!waitMs(1000)) return false;  // lúc rảnh đo thưa, nên chờ đo lại đủ 3 ô
  for (int i = 0; i < 3; i++) {
    if (job.target[i] == 0) continue;  // mẻ này không dùng màu này
    if (level[i] == SENSOR_BROKEN) {
      errorText = SENSOR_ERROR[i];
      return false;
    }
    float available = level[i] * calib.gramPerPercent[i];
    if (available < job.target[i] + RESERVE_GRAM) {
      errorText = LOW_ERROR[i];
      return false;
    }
  }
  return true;
}

// Màu chảy thêm bao nhiêu sau mốc định tắt là do bơm, ống và độ đặc của màu, nên đo được sau mỗi mẻ.
// Tính từ mốc định tắt chứ không từ số cân lúc tắt, vì cân đọc trễ một nhịp nên bơm luôn tắt hơi muộn.
// Mỗi lần chỉ dịch nửa đường tới số vừa đo, để một mẻ bất thường không kéo lệch hẳn.
void learnStopEarly(int color, float target, float overrun) {
  // Lượng nhỏ thì bơm chưa chảy đều; âm hoặc quá lớn là do cân rung hay có người chạm vào
  if (target < 15 || overrun < 0 || overrun > 2 * STOP_EARLY_MAX) return;
  float next = job.calibrating ? overrun : (calib.stopEarly[color] + overrun) / 2;
  next = constrain(next, STOP_EARLY_MIN, STOP_EARLY_MAX);
  if (fabs(next - calib.stopEarly[color]) < 0.05) return;  // đổi không đáng kể thì đỡ một lần ghi flash
  calib.stopEarly[color] = next;
  saveCalibration();
  logLine("Bơm %s chảy thêm %.2f g, lần sau tắt sớm %.2f g", PAINT_NAME[color], overrun, next);
}

bool pumpColor(int color) {
  float target = job.target[color];
  if (target == 0) return true;  // mẻ này không dùng màu này
  // Lượng nhỏ thì bơm chưa kịp chảy mạnh, nên màu chảy thêm cũng ít hơn
  float stopEarly = min(calib.stopEarly[color], target * 0.6f);

  state = PUMP_STATE[color];
  logLine("GPIO%d BẬT: bơm %s, cần %.1f g", PUMP_PIN[color], PAINT_NAME[color], target);
  float startWeight = weight;
  float lastWeight = weight;       // để phát hiện cân không tăng
  uint32_t lastFlowTime = millis();

  while (pumped[color] < target - stopEarly) {
    if (mustStop()) return false;

    float left = target - pumped[color];
    setPump(color, left > SLOW_WHEN_LEFT ? FAST_SPEED : SLOW_SPEED);
    vTaskDelay(pdMS_TO_TICKS(20));
    if (trayMissing()) continue;  // vòng sau sẽ dừng
    pumped[color] = weight - startWeight;

    if (weight > lastWeight + 1) {
      lastWeight = weight;
      lastFlowTime = millis();
    }
    if (millis() - lastFlowTime > NO_FLOW_MS) {
      errorText = "Nghet ong/het mau";
      return false;
    }
  }

  setPump(color, 0);
  state = "SETTLE";
  bool ok = waitMs(SETTLE_MS);
  if (!trayMissing()) pumped[color] = weight - startWeight;  // tính cả phần chảy thêm
  logLine("GPIO%d TẮT: cân được %.1f g %s", PUMP_PIN[color], (float)pumped[color], PAINT_NAME[color]);
  if (ok) learnStopEarly(color, target, pumped[color] - (target - stopEarly));
  return ok;
}

bool runJob() {
  state = "CHECK";
  if (!checkLevels()) return false;

  logLine("Cảm biến mức: xanh lơ %d%%, hồng %d%%, vàng %d%%", level[0], level[1], level[2]);

  state = "TARE";
  if (!waitMs(1000)) return false;
  emptyWeight = weight;
  logLine("Trừ bì: khay nặng %.1f g", (float)emptyWeight);

  for (int i = 0; i < 3; i++) {
    if (!pumpColor(i)) return false;
  }

  if (job.calibrating) return true;

  state = "STIR";  // khuấy sau cùng, vì rung làm cân đọc sai
  digitalWrite(STIR_PIN, HIGH);
  logLine("GPIO%d BẬT: khuấy %d giây", STIR_PIN, (int)(STIR_MS / 1000));
  return waitMs(STIR_MS);
}

void controlTask(void *) {
  for (;;) {
    xQueueReceive(commandQueue, &job, portMAX_DELAY);  // ngủ đến khi có lệnh

    setCpuFrequencyMhz(CPU_BUSY_MHZ);
    logLine("Nhận lệnh pha %s: xanh lơ %.1f, hồng %.1f, vàng %.1f g", job.name, job.target[0], job.target[1], job.target[2]);
    for (int i = 0; i < 3; i++) pumped[i] = 0;
    errorText = "";
    emptyWeight = weight;

    bool ok = saveJobStart();
    if (!ok) errorText = "Loi bo nho flash";
    if (ok) ok = runJob();
    allMotorsOff();

    if (ok) state = "DONE";
    else if (errorText[0] != '\0') state = "ERROR";
    else state = "STOPPED";

    logLine("Tắt hết động cơ. %s %s: xanh lơ %.1f, hồng %.1f, vàng %.1f g %s", job.name, state, (float)pumped[0], (float)pumped[1], (float)pumped[2], errorText);
    saveJobEnd();
    setCpuFrequencyMhz(CPU_IDLE_MHZ);
  }
}

// Gửi lệnh cho controlTask. Trả về lý do từ chối, hoặc chuỗi rỗng nếu nhận.
// Web kiểm tra rồi, server kiểm tra rồi, ở đây vẫn kiểm tra lại: máy là nơi cuối cùng trước khi bơm.
const char *startJob(const Command &command) {
  if (!calib.ready) return "Chua hieu chuan";
  float total = 0;
  for (float gram : command.target) {
    if (!(gram >= 0)) return "Cong thuc sai";
    total += gram;
  }
  if (total < MIN_BATCH_GRAM - 0.5 || total > MAX_BATCH_GRAM + 0.5) return "Co me 30-300 g";
  if (trayMissing()) return "Chua dat khay";
  if (trayDirty()) return "Khay con mau";

  // Xem "busy" và đặt "busy" trong cùng một khóa. Nếu không, nút trên máy (loop) và lệnh từ web
  // (mqttTask) đến cùng lúc có thể cùng thấy máy rảnh.
  if (freeSlot() < 0) return "Day bo nho";  // 40 mẻ chưa gửi được: pha nữa thì mất kết quả
  xSemaphoreTake(jobLock, portMAX_DELAY);
  bool accepted = !busy;
  if (accepted) {
    busy = true;
    stopRequested = false;  // xóa ở đây chứ không phải lúc controlTask bắt đầu: lệnh Dừng tới ngay sau vẫn còn
    xQueueSend(commandQueue, &command, 0);
  }
  xSemaphoreGive(jobLock);
  return accepted ? "" : "Dang pha me khac";
}

// ==================== 6. HIỆU CHUẨN ====================
// Làm từng bước theo trang Cài đặt trên web. Mỗi bước đo xong là lưu vào flash ngay.

// Đọc số HX711 trong hai giây, lấy trung bình. spread là khoảng dao động, lớn tức là cân đang rung.
float averageRaw(float &spread) {
  float low = scaleRaw, high = scaleRaw, total = 0;
  for (int i = 0; i < 10; i++) {
    vTaskDelay(pdMS_TO_TICKS(200));
    float value = scaleRaw;
    low = min(low, value);
    high = max(high, value);
    total += value;
  }
  spread = high - low;
  return total / 10;
}

// Trả về lý do không làm được, hoặc chuỗi rỗng.
const char *calibrate(const char *id, const char *step, int color, float gram) {
  if (busy) return "Dang pha me khac";
  if (color < 0 || color > 2) return "Cong thuc sai";
  float spread;

  if (strcmp(step, "zero") == 0) {  // 1. bàn cân để trống
    calib.scaleZero = averageRaw(spread);

  } else if (strcmp(step, "weight") == 0) {  // 2. đặt vật đã biết nặng bao nhiêu gam
    if (!(gram >= 100 && gram <= 5000)) return "So gam sai";
    float change = averageRaw(spread) - calib.scaleZero;
    if (fabs(change) < 20) return "Can khong doi so";  // đứt dây, hoặc chưa đặt vật lên
    if (spread > fabs(change) * 0.02) return "Can dang rung";
    calib.scalePerGram = change / gram;  // âm cũng được: hai dây của cân nối ngược

  } else if (strcmp(step, "tray") == 0) {  // 3. đặt khay rỗng và thanh khuấy
    float trayGram = (averageRaw(spread) - calib.scaleZero) / calib.scalePerGram;
    if (spread > fabs(calib.scalePerGram) * 3) return "Can dang rung";
    if (trayGram < TRAY_MIN_GRAM + 20) return "Khay qua nhe";
    calib.trayGram = trayGram;
    calib.ready = true;

  } else if (strcmp(step, "bottle") == 0) {  // 4. chai đầy chứa bao nhiêu gam
    if (!(gram >= 100 && gram <= 5000)) return "So gam sai";
    calib.gramPerPercent[color] = gram / 100;

  } else if (strcmp(step, "pump") == 0) {  // 5. bơm thử 30 g để đo phần chảy thêm sau khi tắt
    Command command = {};
    strlcpy(command.id, id, sizeof(command.id));
    snprintf(command.name, sizeof(command.name), "Chinh bom %c", "CMY"[color]);
    command.target[color] = MIN_BATCH_GRAM;
    command.calibrating = true;
    return startJob(command);

  } else {
    return "Lenh la";
  }
  saveCalibration();
  logLine("Hiệu chuẩn %s: gốc %.0f, mỗi gam %.3f, khay %.1f g", step, calib.scaleZero, calib.scalePerGram, calib.trayGram);
  return "";
}

// ==================== 7. TRANG CÀI ĐẶT LẦN ĐẦU ====================
// Máy mới chưa biết Wi-Fi nào, nên tự phát một mạng Wi-Fi riêng. Tên mạng và mật khẩu hiện trên LCD.
// Dùng điện thoại vào mạng đó, mở http://192.168.4.1, nhập Wi-Fi nhà và dán mã cài đặt lấy từ web.
// Muốn vào lại (đổi Wi-Fi, đổi server): giữ nút Chọn màu trong lúc cắm điện.

bool setupAsked = false;  // giữ nút Chọn màu lúc cắm điện
bool setupMode = false;
char setupWifi[16];  // tên mạng máy phát ra
char setupPass[12];  // mật khẩu ngẫu nhiên, mỗi lần bật một khác
WebServer setupSite(80);

const char SETUP_PAGE[] = R"(<!doctype html><html lang="vi"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>Cài đặt COLMIX</title>
<style>body{font:17px system-ui;max-width:420px;margin:24px auto;padding:0 16px;color:#24332c}
label{display:block;margin:16px 0 4px}input,textarea,button{font:inherit;width:100%%;box-sizing:border-box;padding:11px;
border:1px solid #b9c2b6;border-radius:10px}button{margin-top:20px;background:#476a58;color:#fff;border:0}</style>
<h1>Cài đặt COLMIX</h1><p role="alert"><b>%s</b></p><form method="post">
<label for="w">Tên Wi-Fi (loại 2,4 GHz)</label><input id="w" name="wifi" maxlength="32" required autocapitalize="none">
<label for="p">Mật khẩu Wi-Fi</label><input id="p" name="pass" maxlength="63" autocapitalize="none">
<label for="c">Mã cài đặt%s</label><textarea id="c" name="code" rows="6" %s></textarea>
<button>Lưu</button></form></html>)";

void sendSetupPage(const char *message) {
  static char page[2000];
  // Đã có mã rồi thì được để trống, để chỉ đổi Wi-Fi
  snprintf(page, sizeof(page), SETUP_PAGE, message, hasSetup() ? " (để trống nếu chỉ đổi Wi-Fi)" : "", hasSetup() ? "" : "required");
  setupSite.send(200, "text/html; charset=utf-8", page);
}

// Ghép Wi-Fi vào mã cài đặt rồi lưu cả vào flash. Trả về lý do không lưu được, hoặc chuỗi rỗng.
const char *joinSetup(const char *wifi, const char *pass, const char *code) {
  size_t length = strlen(pass);
  if (wifi[0] == '\0') return "Chưa nhập tên Wi-Fi.";
  if (length > 0 && length < 8) return "Mật khẩu Wi-Fi phải từ 8 ký tự.";
  String old = setupFlash.getString("json", "");
  JsonDocument doc;
  if (deserializeJson(doc, code[0] == '\0' ? old.c_str() : code)) return "Mã cài đặt không đúng, hãy chép lại cả đoạn.";
  doc["wifi"] = wifi;
  doc["wifiPass"] = pass;
  if (measureJson(doc) >= sizeof(setupText)) return "Mã cài đặt quá dài.";
  serializeJson(doc, setupText, sizeof(setupText));
  return saveSetup(setupText) ? "" : "Mã cài đặt thiếu thông tin, hãy chép lại cả đoạn.";
}

// Chạy thay cho phần MQTT đến khi cài đặt xong thì khởi động lại. Pha bằng nút trên máy vẫn dùng được.
void runSetupSite() {
  static bool saved = false;
  WiFi.mode(WIFI_AP);  // bật sóng trước: số ngẫu nhiên của ESP32 lấy từ nhiễu của sóng
  snprintf(setupWifi, sizeof(setupWifi), "COLMIX-%04X", (unsigned)(esp_random() & 0xFFFF));
  snprintf(setupPass, sizeof(setupPass), "%08u", (unsigned)(esp_random() % 100000000));
  WiFi.softAP(setupWifi, setupPass);
  setupMode = true;
  logLine("Trang cài đặt đang mở, xem tên Wi-Fi và mật khẩu trên LCD");

  setupSite.on("/", HTTP_GET, [] { sendSetupPage(""); });
  setupSite.on("/", HTTP_POST, [] {
    const char *error = joinSetup(setupSite.arg("wifi").c_str(), setupSite.arg("pass").c_str(), setupSite.arg("code").c_str());
    if (error[0] != '\0') return sendSetupPage(error);
    setupSite.send(200, "text/plain; charset=utf-8", "Đã lưu. Máy đang khởi động lại, xem chữ ONLINE trên màn hình của máy.");
    saved = true;
  });
  setupSite.begin();
  while (!saved || busy) {  // đang pha dở thì chờ xong mẻ mới khởi động lại
    setupSite.handleClient();
    vTaskDelay(pdMS_TO_TICKS(10));
  }
  vTaskDelay(pdMS_TO_TICKS(1000));  // cho trình duyệt nhận xong câu trả lời
  ESP.restart();
}

// Cách thứ hai, dùng cáp USB hoặc Wokwi: dán nguyên mã cài đặt vào Serial Monitor rồi Enter.
void readSetupFromSerial() {
  static size_t length = 0;
  while (Serial.available()) {
    char letter = Serial.read();
    if (letter != '\n' && length < sizeof(setupText) - 1) {
      setupText[length++] = letter;
      continue;
    }
    setupText[length] = '\0';
    bool isCode = setupText[0] == '{';
    length = 0;
    if (!isCode) continue;
    if (busy || !saveSetup(setupText)) {
      logLine("Mã cài đặt không đúng, hoặc máy đang pha");
      continue;
    }
    logLine("Đã lưu mã cài đặt, khởi động lại");
    delay(200);
    ESP.restart();
  }
}

// ==================== 8. MQTT ====================

uint32_t lastResultSent = 0;

void sendJson(const char *kind, JsonDocument &doc) {
  char text[512];
  serializeJson(doc, text);
  mqtt.publish(topicOf(kind).c_str(), text);
}

// Trả lời server: đã nhận lệnh, hay từ chối vì lý do gì.
void replyTo(const char *commandId, const char *error) {
  JsonDocument doc;
  doc["commandId"] = commandId;
  doc["ok"] = error[0] == '\0';
  doc["error"] = error;
  sendJson("reply", doc);
  if (error[0] != '\0') logLine("Từ chối lệnh: %s", error);
}

void handleMix(JsonDocument &doc) {
  Command command = {};
  strlcpy(command.id, doc["commandId"] | "", sizeof(command.id));
  strlcpy(command.name, doc["label"] | "", sizeof(command.name));
  static char lastId[24] = "";
  if (strcmp(command.id, lastId) == 0) return;  // MQTT QoS 1 có thể gửi trùng

  float total = doc["totalGram"];
  float c = doc["c"], m = doc["m"], y = doc["y"];  // phần trăm
  if (!(fabs(c + m + y - 100) <= 0.5)) return replyTo(command.id, "Cong thuc sai");
  command.target[0] = total * c / 100;
  command.target[1] = total * m / 100;
  command.target[2] = total * y / 100;
  const char *error = startJob(command);
  if (error[0] == '\0') strlcpy(lastId, command.id, sizeof(lastId));
  replyTo(command.id, error);
}

void handleCalibrate(JsonDocument &doc) {
  const char *id = doc["commandId"] | "";
  replyTo(id, calibrate(id, doc["step"] | "", doc["color"] | 0, doc["gram"] | 0.0f));
}

// Server báo đã lưu kết quả vào database, xóa khỏi flash được rồi.
void handleAck(JsonDocument &doc) {
  const char *id = doc["commandId"] | "";
  xSemaphoreTake(resultLock, portMAX_DELAY);
  int slot = oldestSlot();
  if (slot >= 0 && strcmp(id, results[slot].id) == 0) {
    results[slot] = {};
    flash.remove(slotName(slot));
    lastResultSent = 0;  // để gửi ngay kết quả kế tiếp
    logLine("Server đã lưu mẻ, xóa khỏi flash");
  }
  xSemaphoreGive(resultLock);
}

#if MO_PHONG
// CHỈ CÓ TRONG MÔ PHỎNG: thay tay người. Nó chỉ đổi số trên cân, máy vẫn phải tự đọc cân để biết.
void moveSimTray(const char *step) {
  if (strcmp(step, "lift") == 0) simTrayAway = true;
  if (strcmp(step, "pour") == 0) simTrayPoured = true;
  if (strcmp(step, "place") == 0) simTrayAway = false;
  if (strcmp(step, "weight") == 0) simWeight = 500;  // đặt quả cân mẫu 500 g
  if (strcmp(step, "unweight") == 0) simWeight = 0;
}
#endif

void onMessage(char *, byte *payload, unsigned int length) {
  JsonDocument doc;
  deserializeJson(doc, payload, length);
  if (doc["action"] == "mix") handleMix(doc);
  if (doc["action"] == "stop") {
    stopRequested = true;
    logLine("Nhận lệnh dừng");
  }
  if (doc["action"] == "ack") handleAck(doc);
  if (doc["action"] == "calibrate") handleCalibrate(doc);
#if MO_PHONG
  if (doc["action"] == "tray") moveSimTray(doc["step"] | "");
#endif
}

const char *trayState() {
  if (trayMissing()) return "MISSING";
  return trayDirty() ? "DIRTY" : "CLEAN";
}

const char *trayText() {
  if (trayMissing()) return "chưa có khay";
  return trayDirty() ? "khay có màu" : "khay trống";
}

void sendTelemetry() {
  JsonDocument doc;
  doc["commandId"] = job.id;
  doc["label"] = job.name;
  doc["state"] = state;
  doc["error"] = errorText;
  doc["tray"] = trayState();
  doc["trayGram"] = weight - calib.trayGram;
  doc["weight"] = weight - emptyWeight;
  for (int i = 0; i < 3; i++) {
    doc["gram"][i] = pumped[i];
    doc["target"][i] = job.target[i];
    doc["level"][i] = level[i];
  }
  sendJson("telemetry", doc);
}

// Máy này là máy gì, hệ số đang dùng là bao nhiêu. Gửi lúc vừa nối và mỗi khi hệ số đổi.
void sendConfig() {
  JsonDocument doc;
  doc["firmware"] = FIRMWARE;
  doc["simulated"] = (bool)MO_PHONG;
  doc["ready"] = calib.ready;
  doc["scaleZero"] = calib.scaleZero;
  doc["scalePerGram"] = calib.scalePerGram;
  doc["trayGram"] = calib.trayGram;
  for (int i = 0; i < 3; i++) {
    doc["gramPerPercent"][i] = calib.gramPerPercent[i];
    doc["stopEarly"][i] = calib.stopEarly[i];
  }
  sendJson("config", doc);
}

// Gửi kết quả cũ nhất, 3 giây một lần, cho đến khi server xác nhận.
void sendOldestResult() {
  xSemaphoreTake(resultLock, portMAX_DELAY);
  int slot = oldestSlot();
  Result r = {};
  if (slot >= 0) r = results[slot];
  xSemaphoreGive(resultLock);

  if (slot < 0) return;
  if (lastResultSent != 0 && millis() - lastResultSent < 3000) return;
  lastResultSent = millis();

  JsonDocument doc;
  doc["commandId"] = r.id;
  doc["label"] = r.name;
  doc["state"] = r.state;
  doc["error"] = r.error;
  doc["endedAt"] = r.endedAt;
  for (int i = 0; i < 3; i++) {
    doc["gram"][i] = r.pumped[i];
    doc["target"][i] = r.target[i];
  }
  sendJson("result", doc);
}

// Gửi các dòng nhật ký đang chờ. Chép ra rồi mở khóa, xong mới gửi: mạng có thể treo vài giây,
// trong lúc đó controlTask vẫn phải ghi nhật ký được mà không phải chờ.
void sendLogs() {
  static char copy[MAX_LOGS][120];  // static vì 2 KB là quá nhiều cho ngăn xếp
  xSemaphoreTake(logLock, portMAX_DELAY);
  int count = logCount;
  memcpy(copy, logs, sizeof(logs[0]) * count);
  logCount = 0;
  xSemaphoreGive(logLock);
  for (int i = 0; i < count; i++) mqtt.publish(topicOf("log").c_str(), copy[i]);
}

void connectMqtt() {
  // Client ID là mã máy: nối lại thì broker tự bỏ kết nối cũ còn treo.
  // Last Will: ESP32 mất kết nối đột ngột thì broker tự gửi "offline" thay nó.
  String status = topicOf("status");
  bool ok = mqtt.connect(config.id, config.id, config.key, status.c_str(), 1, true, "offline");
  if (!ok) {
    // -2 là không tới được server, hoặc chứng chỉ không đúng. 5 là sai khóa, hoặc máy đã bị thu hồi
    static int lastError = 0;
    if (mqtt.state() != lastError) logLine("Chưa nối được server, mã lỗi %d", mqtt.state());
    lastError = mqtt.state();
    vTaskDelay(pdMS_TO_TICKS(2000));  // chờ rồi vòng sau thử lại
    return;
  }
  mqtt.publish(status.c_str(), "online", true);
  mqtt.subscribe(topicOf("cmd").c_str(), 1);
  configChanged = true;
  logLine("MQTT đã nối, đang nghe %s", topicOf("cmd").c_str());
}

void mqttTask(void *) {
  if (!hasSetup() || setupAsked) runSetupSite();  // xong thì khởi động lại, không quay về đây
  WiFi.mode(WIFI_STA);
  WiFi.begin(config.wifiName, config.wifiPass);
  WiFi.setAutoReconnect(true);
  WiFi.setSleep(true);  // Wi-Fi chợp mắt giữa các lần nhận sóng để đỡ tốn điện
  configTime(0, 0, "pool.ntp.org");
  wifiClient.setCACert(config.ca);
  wifiClient.setHandshakeTimeout(10);  // giây
  mqtt.setServer(config.host, config.port);
  mqtt.setCallback(onMessage);
  mqtt.setBufferSize(768);

  uint32_t lastSent = 0;
  const char *lastState = "";
  const char *lastTray = "";
  for (;;) {
    if (WiFi.status() == WL_CONNECTED && !mqtt.connected()) connectMqtt();

    mqttOnline = mqtt.connected();
    if (mqttOnline) {
      mqtt.loop();  // nhận tin mới, gọi onMessage()
      sendOldestResult();
      sendLogs();
      if (configChanged) {
        configChanged = false;
        sendConfig();
      }

      // Đổi trạng thái thì gửi ngay, còn lại gửi theo chu kỳ
      uint32_t period = busy ? SEND_BUSY_MS : SEND_IDLE_MS;
      if (state != lastState || trayState() != lastTray || millis() - lastSent > period) {
        lastSent = millis();
        lastState = state;
        if (trayState() != lastTray) logLine("Cân %.1f g: %s", (float)weight, trayText());
        lastTray = trayState();
        sendTelemetry();
      }
    }
    vTaskDelay(pdMS_TO_TICKS(20));
  }
}

// ==================== 9. NÚT BẤM VÀ LCD ====================

// Trả về true đúng một lần cho mỗi lần nhấn.
bool justPressed(int pin, bool &wasDown) {
  bool isDown = digitalRead(pin) == LOW;
  bool pressed = isDown && !wasDown;
  wasDown = isDown;
  return pressed;
}

void printLine(int row, const char *text) {
  char padded[21];
  snprintf(padded, sizeof(padded), "%-20s", text);  // thêm dấu cách để xóa chữ cũ
  lcd.setCursor(0, row);
  lcd.print(padded);
}

void updateLcd() {
  char text[32];
  const char *name = busy ? job.name : PRESETS[selectedPreset].name;
  snprintf(text, sizeof(text), "%-10s %s", name, mqttOnline ? "ONLINE" : "OFFLINE");
  printLine(0, text);

  bool hasError = errorText[0] != '\0';
  const char *line = hasError ? errorText : state;
  if (!busy && !hasError && trayDirty()) line = "Khay con mau";
  if (!busy && trayMissing()) line = "Chua dat khay";
  if (!busy && !calib.ready) line = "Chua hieu chuan";
  if (!busy && freeSlot() < 0) line = "Day bo nho, can mang";
  printLine(1, line);

  snprintf(text, sizeof(text), "C%.0f M%.0f Y%.0f g", pumped[0], pumped[1], pumped[2]);
  printLine(2, text);

  char percent[3][8];
  for (int i = 0; i < 3; i++) {
    if (level[i] == SENSOR_BROKEN) strlcpy(percent[i], "LOI", sizeof(percent[i]));
    else snprintf(percent[i], sizeof(percent[i]), "%d", level[i]);
  }
  snprintf(text, sizeof(text), "Muc %s/%s/%s%%", percent[0], percent[1], percent[2]);
  printLine(3, text);
}

// Máy đang chờ cài đặt: chỉ cho người dùng cách vào trang cài đặt.
void showSetupLcd() {
  char text[32];
  printLine(0, "CAI DAT: VAO WI-FI");
  printLine(1, setupWifi);
  snprintf(text, sizeof(text), "Mat khau %s", setupPass);
  printLine(2, text);
  printLine(3, "http://192.168.4.1");
}

void setBacklight(bool on) {
  static bool isOn = true;
  if (on == isOn) return;
  isOn = on;
  if (on) lcd.backlight();
  else lcd.noBacklight();
}

// ==================== 10. SETUP VÀ LOOP ====================

#if !MO_PHONG
// Board thử có địa chỉ MAC gốc toàn số 0 (xem phan-cung/REPORT.txt), để vậy thì trùng nhau và router từ chối.
// Khi đó dùng một MAC ngẫu nhiên, lưu trong flash và đặt vào RAM mỗi lần bật. KHÔNG ghi eFuse.
void fixMissingMac() {
  uint8_t mac[6] = {};
  esp_efuse_mac_get_default(mac);
  for (uint8_t part : mac) {
    if (part != 0) return;  // MAC gốc bình thường
  }
  if (setupFlash.getBytes("mac", mac, sizeof(mac)) != sizeof(mac)) {
    esp_fill_random(mac, sizeof(mac));
    mac[0] = 0x02;  // dạng "tự đặt" theo chuẩn, không trùng với hãng nào
    setupFlash.putBytes("mac", mac, sizeof(mac));
  }
  esp_base_mac_addr_set(mac);
  logLine("MAC gốc toàn số 0, dùng tạm %02x:%02x:%02x:%02x:%02x:%02x", mac[0], mac[1], mac[2], mac[3], mac[4], mac[5]);
}
#endif

void setup() {
  Serial.setRxBufferSize(2048);  // đủ chứa một mã cài đặt dán vào một lần
  Serial.begin(115200);
  for (int i = 0; i < 3; i++) {
    pinMode(PUMP_PIN[i], OUTPUT);
    pinMode(TRIG_PIN[i], OUTPUT);
    pinMode(ECHO_PIN[i], INPUT);
  }
  pinMode(STIR_PIN, OUTPUT);
  pinMode(HX711_DATA, INPUT);
  pinMode(HX711_CLOCK, OUTPUT);
  pinMode(BUTTON_SELECT, INPUT_PULLUP);
  pinMode(BUTTON_START, INPUT_PULLUP);
  pinMode(BUTTON_STOP, INPUT_PULLUP);
  pinMode(CLOG_SWITCH, INPUT);
  allMotorsOff();
  lcd.init();
  lcd.backlight();
  setCpuFrequencyMhz(CPU_IDLE_MHZ);

  // Đo mức màu ngay, để tin đầu tiên gửi lên web đã có số đúng
  // Đo ba lượt vì phải ba lần không có sóng mới kết luận là cảm biến hỏng
  for (int i = 0; i < 9; i++) level[i % 3] = readLevel(i % 3);

  loadSetup();
  loadCalibration();
  loadResults();
  resultLock = xSemaphoreCreateMutex();
  logLock = xSemaphoreCreateMutex();
  jobLock = xSemaphoreCreateMutex();
  setupAsked = digitalRead(BUTTON_SELECT) == LOW;
#if !MO_PHONG
  fixMissingMac();
#endif
  commandQueue = xQueueCreate(1, sizeof(Command));

  // Tham số: hàm, tên, bộ nhớ, -, độ ưu tiên, -, lõi CPU
  xTaskCreatePinnedToCore(controlTask, "control", 4096, NULL, 3, NULL, 1);
  xTaskCreatePinnedToCore(sensorTask, "sensor", 4096, NULL, 2, NULL, 1);
  xTaskCreatePinnedToCore(mqttTask, "mqtt", 12288, NULL, 1, NULL, 0);
}

void loop() {
  static bool selectWasDown = false;
  static bool startWasDown = false;
  static uint32_t lastActive = 0;
  static bool usingButtons = false;  // đang cài đặt mà có người bấm nút để pha
  static uint32_t lastLcdUpdate = 0;

  if (justPressed(BUTTON_SELECT, selectWasDown)) {
    selectedPreset = (selectedPreset + 1) % PRESET_COUNT;
    lastActive = millis();
    usingButtons = true;
  }
  if (justPressed(BUTTON_START, startWasDown)) {
    Command command = PRESETS[selectedPreset];
    snprintf(command.id, sizeof(command.id), "l-%08x%08x", (unsigned)esp_random(), (unsigned)esp_random());
    const char *error = startJob(command);
    if (error[0] != '\0') logLine("Nút Bắt đầu bị từ chối: %s", error);
    lastActive = millis();
    usingButtons = true;
  }

  if (busy) lastActive = millis();
  if (millis() - lastActive > 15000) usingButtons = false;
  bool showSetup = setupMode && !busy && !usingButtons;
  setBacklight(showSetup || millis() - lastActive < LCD_OFF_MS);
  readSetupFromSerial();

  if (millis() - lastLcdUpdate > 300) {
    lastLcdUpdate = millis();
    if (showSetup) showSetupLcd();
    else updateLcd();
  }
  delay(50);  // đủ để chống dội nút
}
