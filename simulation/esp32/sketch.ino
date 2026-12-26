/*
  COLMIX, MÁY PHA MÀU IoT - ESP32 (Arduino + FreeRTOS)

  Máy có hai board. Arduino Nano đọc cân và ba cảm biến mức rồi gửi số qua UART (xem nano/nano.ino).
  ESP32 nhận số đó, bật tắt bơm và khuấy, nối Wi-Fi và nói chuyện với server. Máy không có màn hình hay nút:
  chọn màu, pha, dừng, cài đặt đều làm trên web.

  Quy trình một mẻ:
    kiểm tra mức màu -> trừ bì -> bơm C -> bơm M -> bơm Y -> khuấy -> xong
  Cân tự biết chưa có khay, khay trống, hay khay còn màu. Có khay là pha được.

  Có 3 task chạy song song, cộng với loop():
    controlTask  chạy quy trình pha, bật/tắt bơm        (ưu tiên cao nhất)
    sensorTask   nhận số cân và mức màu từ Nano
    mqttTask     giữ Wi-Fi/MQTT, nhận lệnh, gửi trạng thái
    loop()       nút BOOT trên board, mã cài đặt dán qua cáp USB

  Thứ tự trong file:
    1. Cấu hình   2. Dữ liệu dùng chung   3. Cài đặt và kết quả trong flash
    4. Số đo từ Nano                      5. Điều khiển
    6. Hiệu chuẩn                         7. Trang cài đặt lần đầu
    8. MQTT                               9. setup() và loop()

  Phần chỉ có trong máy ảo nằm trong #if MO_PHONG.
*/
// 1: máy ảo chạy trên máy tính. 0: máy thật. Makefile tự đặt cho đúng.
#ifndef MO_PHONG
#define MO_PHONG 0
#endif

const char *const FIRMWARE = "3.0";

#include <stdarg.h>
#include <WiFi.h>
#include <WiFiClientSecure.h>
#include <WebServer.h>
#include <PubSubClient.h>
#include <ArduinoJson.h>
#include <Preferences.h>
#include <esp_task_wdt.h>
#if !MO_PHONG
#include <esp_mac.h>
#endif
#include "kieu.h"

// ==================== 1. CẤU HÌNH ====================

// Wi-Fi, địa chỉ server, mã và khóa của máy không nằm trong code mà nằm trong flash, xem mục 3.

// Mảng 3 phần tử luôn theo thứ tự: C (xanh lơ), M (hồng), Y (vàng)
const int PUMP_PIN[3] = {25, 32, 33};
const int STIR_PIN = 27;
const int DRIVER_SLEEP = 26;  // EEP của hai DRV8833: mức thấp thì driver ngủ, động cơ chắc chắn tắt
const int DRIVER_FAULT = 13;  // ULT của hai DRV8833: mức thấp là quá dòng hoặc quá nóng
const int NANO_RX = 16;       // nhận số đo từ chân D10 của Nano, qua cầu chia áp
const int NANO_BAUD = 38400;
const int BOOT_BUTTON = 0;    // nút có sẵn trên board: giữ 3 giây để mở lại trang cài đặt

// Bơm nhanh, gần đủ thì bơm chậm, rồi ngắt sớm một chút vì màu còn chảy thêm
const int FAST_SPEED = 255;  // PWM từ 0 đến 255
// Bơm chậm là quay hết công suất từng nhịp ngắn rồi nghỉ, không phải hạ PWM:
// bơm nhu động nhỏ không đủ lực quay ở công suất thấp, nó đứng im và rít.
const uint32_t PULSE_MS = 500;     // một nhịp
const uint32_t PULSE_ON_MS = 200;  // phần quay trong mỗi nhịp
const float SLOW_WHEN_LEFT = 8;     // còn 8 gam thì bơm chậm
// Ngắt sớm bao nhiêu gam thì mỗi bơm một khác, máy tự học (xem learnStopEarly).
// Hai giới hạn này để một lần đo sai không làm hỏng các mẻ sau.
const float STOP_EARLY_MIN = 0.3;
const float STOP_EARLY_MAX = 3;

const float MIN_BATCH_GRAM = 5;      // nhỏ hơn thì sai số của cân là đáng kể
const float CALIBRATE_GRAM = 30;     // mẻ bơm thử lúc hiệu chuẩn
const float MAX_BATCH_GRAM = 300;

const uint32_t NO_FLOW_MS = 10000;  // bơm chừng này mà cân không tăng quá 1 g -> báo lỗi. Đủ để màu đi hết ống còn rỗng
const uint32_t SETTLE_MS = 2000;    // chờ cân đứng yên
const int DEFAULT_STIR_SECONDS = 45;  // chỉnh được trên web cho từng máy, xem setStirSeconds
const int MAX_STIR_SECONDS = 1800;
const float MAX_TEST_SECONDS = 10;  // quay thử một động cơ lâu nhất là chừng này
// Nano gửi 10 dòng/giây. Im lặng lâu hơn mức này là đứt dây, Nano treo hoặc cân hỏng: không được bơm tiếp.
// Máy ảo chạy nhanh gấp 5 khi test nên phải nới ra, nếu không thì máy tính bận một chút là báo nhầm.
const uint32_t SCALE_LOST_MS = MO_PHONG ? 1500 : 500;
const uint32_t DRIVER_START_MS = 1000;  // động cơ vừa quay thì dòng vọt lên cao là bình thường, không xét quá tải
const uint32_t DRIVER_FAULT_MS = 1000;  // sau đó mà driver báo lỗi liền chừng này thì dừng
const uint32_t HANG_MS = 3000;         // controlTask đứng im lâu hơn mức này thì khởi động lại ESP32

const float MAX_TRAY_GRAM = 500;       // màu cũ còn trong khay cộng mẻ mới không được quá mức này, kẻo tràn
const float TRAY_MIN_GRAM = 10;        // khay rỗng nhẹ hơn mức này thì không phân biệt chắc được với bàn cân trống
const float TRAY_DIRTY_GRAM = 3;       // nặng hơn khay rỗng quá mức này là còn màu

// Hệ số ban đầu, dùng khi máy chưa được hiệu chuẩn
const Calibration DEFAULT_CALIBRATION = {
  MO_PHONG,            // cân mô phỏng đúng sẵn, cân thật thì phải hiệu chuẩn
  0, 1000,             // load cell 2 kg với HX711 cho cỡ 1000 đơn vị mỗi gam
  300,                 // khay của máy ảo
  {7.8, 7.8, 7.8},     // ô 68 x 68 mm, cao 17 cm: đầy là khoảng 780 gam
  {1.2, 1.2, 1.2},     // 3,9 gam/giây x 0,3 giây
};

// Tiết kiệm điện: lúc rảnh thì đo và gửi thưa hơn
const uint32_t SEND_BUSY_MS = 500;
const uint32_t SEND_IDLE_MS = 5000;
const uint32_t SENSOR_BUSY_MS = 10;
const uint32_t SENSOR_IDLE_MS = 100;
const int CPU_BUSY_MHZ = 240;
const int CPU_IDLE_MHZ = 80;           // mức thấp nhất mà Wi-Fi vẫn chạy

// ==================== 2. DỮ LIỆU DÙNG CHUNG ====================

// "volatile" vì nhiều task cùng đọc/ghi các biến này
Command job = {};                     // mẻ đang pha, hoặc mẻ gần nhất
volatile bool busy = false;           // đang pha
volatile bool stopRequested = false;  // web vừa bấm Dừng
const char *volatile state = "IDLE";
const char *volatile errorText = "";
volatile float pumped[3] = {0, 0, 0};  // số gam đã bơm
volatile float weight = 0;             // số cân đang đọc được
volatile float emptyWeight = 0;        // số cân lúc trừ bì
Calibration calib = DEFAULT_CALIBRATION;
volatile bool configChanged = true;    // hệ số vừa đổi, cần báo cho server
const int SENSOR_BROKEN = -1;
volatile int level[3] = {0, 0, 0};     // mức màu còn lại, %, hoặc SENSOR_BROKEN

QueueHandle_t commandQueue;  // chuyển lệnh sang controlTask
SemaphoreHandle_t jobLock;   // giữ khi xem và đặt "busy"
WiFiClientSecure wifiClient;  // mã hóa TLS, và chỉ nối tới server có chứng chỉ do CA của ta ký
PubSubClient mqtt(wifiClient);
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
  strlcpy(out.wifiName, doc["wifi"] | "", sizeof(out.wifiName));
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

volatile int stirSeconds = DEFAULT_STIR_SECONDS;

// Để riêng một khóa trong flash, không nhét vào Calibration: struct đó mà đổi cỡ là mất hết hệ số đã hiệu chuẩn.
const char *setStirSeconds(int seconds) {
  if (seconds < 0 || seconds > MAX_STIR_SECONDS) return "So giay sai";
  stirSeconds = seconds;
  setupFlash.putInt("stir", seconds);
  configChanged = true;
  logLine("Thời gian khuấy: %d giây, dùng từ lần khuấy tới", seconds);
  return "";
}

// Khóa có số 2 vì bản firmware trước dùng thang cân khác, hệ số cũ không còn đúng.
void loadCalibration() {
  Calibration saved;
  if (setupFlash.getBytes("calib2", &saved, sizeof(saved)) == sizeof(saved)) calib = saved;
  stirSeconds = setupFlash.getInt("stir", DEFAULT_STIR_SECONDS);
}

void saveCalibration() {
  setupFlash.putBytes("calib2", &calib, sizeof(calib));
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

// ==================== 4. SỐ ĐO TỪ NANO ====================

const char *const NO_SCALE = "Mat so can";

volatile float scaleRaw = 0;         // số HX711 mới nhất, chưa đổi ra gam; dùng khi hiệu chuẩn
volatile bool scaleSeen = false;     // đã nhận được dòng nào từ Nano chưa
volatile uint32_t lastFrameAt = 0;

// Không còn tin số cân. Khi đó "weight" chỉ là số cũ, không dùng để bơm được.
bool scaleLost() {
  uint32_t last = lastFrameAt;  // chép ra trước: sensorTask có thể đổi nó ngay lúc đang trừ
  return !scaleSeen || millis() - last > SCALE_LOST_MS;
}

// Đọc một dòng của Nano, ví dụ "301250 1 870*0B". Dây chạy gần động cơ nên có thể nhiễu:
// sai mã kiểm tra, thiếu số hay số vô lý thì bỏ cả dòng.
bool parseFrame(const char *line, long &raw, int &color, long &echo) {
  const char *star = strchr(line, '*');
  if (!star) return false;
  uint8_t check = 0;
  for (const char *c = line; c < star; c++) check ^= *c;
  unsigned given;
  char extra;
  if (sscanf(star + 1, "%2x%c", &given, &extra) != 1 || given != check) return false;
  if (sscanf(line, "%ld %d %ld%c", &raw, &color, &echo, &extra) != 4 || extra != '*') return false;
  if (raw <= -0x800000 || raw >= 0x7FFFFF) return false;  // kịch trần: đứt dây load cell
  if (raw == -1) return false;  // HX711 bị ngắt giữa lúc đang đọc thì cả 24 bit đều là 1
  return color >= 0 && color < 3 && echo >= 0;
}

// Mức màu còn lại (%). Cảm biến ở trên nhìn xuống: 3 cm là đầy, 20 cm là cạn.
// Đứt dây thì không có sóng dội về và Nano gửi 0. Nếu cứ thế mà tính thì ra 0 cm, tức là "đầy".
int readLevel(int color, long echo) {
  static int failures[3] = {0, 0, 0};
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
  return weight < calib.trayGram / 2;  // nhẹ hơn nửa khay rỗng là không có khay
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

// Mất số cân lúc rảnh cũng phải hiện lên web, không đợi đến lúc pha. Có số lại thì tự hết.
void showScaleLost() {
  if (busy) return;  // đang pha thì controlTask báo
  if (scaleLost()) {
    if (errorText[0] == '\0') errorText = NO_SCALE;
  } else if (errorText == NO_SCALE && strcmp(state, "ERROR") != 0) {
    errorText = "";
  }
}

void sensorTask(void *) {
  char line[40];
  size_t length = 0;
  for (;;) {
    while (Serial1.available()) {
      char letter = Serial1.read();
      if (letter != '\n') {
        // Dòng quá dài là rác. Vẫn đọc tiếp tới hết dòng, mã kiểm tra sẽ loại nó
        if (length < sizeof(line) - 1) line[length++] = letter;
        continue;
      }
      line[length] = '\0';
      length = 0;
      long raw, echo;
      int color;
      if (!parseFrame(line, raw, color, echo)) continue;
      scaleRaw = raw;
      weight = (raw - calib.scaleZero) / calib.scalePerGram;
      level[color] = readLevel(color, echo);
      lastFrameAt = millis();
      scaleSeen = true;
      checkTray();
    }
    showScaleLost();
    vTaskDelay(pdMS_TO_TICKS(busy ? SENSOR_BUSY_MS : SENSOR_IDLE_MS));
  }
}

// ==================== 5. ĐIỀU KHIỂN ====================
// Các hàm trả về bool: true = làm tiếp, false = dừng mẻ (bấm Dừng hoặc có lỗi).

const char *const PUMP_STATE[3] = {"PUMP_C", "PUMP_M", "PUMP_Y"};
const char *PAINT_NAME[3] = {"xanh lơ", "hồng", "vàng"};

volatile uint32_t faultPulses = 0;
void IRAM_ATTR onDriverFault() { faultPulses = faultPulses + 1; }

// Driver quá dòng thì tự ngắt rồi thử lại sau hơn 1 ms, nên ULT chỉ là các xung ngắn, phải đếm bằng ngắt.
// Hàm này được gọi 20 ms một lần khi đang pha: lần nào cũng thấy lỗi suốt DRIVER_FAULT_MS thì mới dừng.
uint32_t faultSeen = 0, faultSince = 0;
uint32_t motorStartedAt = 0;
bool motorOn[4] = {};  // ba bơm và khuấy

bool driverFailing() {
  bool bad = faultPulses != faultSeen || digitalRead(DRIVER_FAULT) == LOW;
  faultSeen = faultPulses;
  if (!bad || millis() - motorStartedAt < DRIVER_START_MS) faultSince = 0;
  else if (faultSince == 0) faultSince = millis();
  return faultSince != 0 && millis() - faultSince > DRIVER_FAULT_MS;
}

// Gọi trước mỗi lần chạy. Không quên lỗi của lần trước thì driver vừa thức dậy, ULT nháy một cái,
// là bị coi như vẫn quá tải và tắt ngay, lần nào cũng vậy cho tới khi khởi động lại.
void forgetDriverFault() {
  faultSeen = faultPulses;
  faultSince = 0;
}

// Đánh thức driver, và ghi lại lúc động cơ bắt đầu quay.
void noteMotor(int motor, bool on) {
  if (on) digitalWrite(DRIVER_SLEEP, HIGH);
  if (on && !motorOn[motor]) motorStartedAt = millis();
  motorOn[motor] = on;
}

void setPump(int color, int speed) {
  noteMotor(color, speed > 0);
  analogWrite(PUMP_PIN[color], speed);
}

void setStir(bool on) {
  noteMotor(3, on);
  digitalWrite(STIR_PIN, on);
}

void allMotorsOff() {
  for (int i = 0; i < 3; i++) setPump(i, 0);
  setStir(false);
  digitalWrite(DRIVER_SLEEP, LOW);
}

// Phải dừng mẻ ngay: bấm Dừng, hoặc có chuyện mà bơm tiếp là sai hay đổ ra bàn.
// Mọi vòng chờ trong lúc pha đều gọi hàm này, nên cũng là chỗ báo "vẫn sống" cho watchdog.
bool mustStop() {
  esp_task_wdt_reset();
  bool failing = driverFailing();
  if (scaleLost()) errorText = NO_SCALE;  // xét trước khay: mất số cân thì không biết khay còn hay không
  else if (failing) errorText = "Driver qua tai";
  else if (trayMissing()) errorText = "Khay bi nhac ra";
  else return stopRequested;
  return true;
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

// Cảm biến mức chỉ để nhắc, không chặn: nó hay sai vì chai hẹp, và hết màu thật thì cân sẽ thấy (NO_FLOW_MS).
bool checkLevels() {
  if (!waitMs(1000)) return false;  // chờ số mới của đủ 3 ô
  for (int i = 0; i < 3; i++) {
    if (job.target[i] == 0) continue;  // mẻ này không dùng màu này
    if (level[i] == SENSOR_BROKEN) logLine("Nhắc: không đo được mức %s, vẫn pha", PAINT_NAME[i]);
    else if (level[i] * calib.gramPerPercent[i] < job.target[i]) logLine("Nhắc: có thể không đủ %s, vẫn pha", PAINT_NAME[i]);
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
  uint32_t startTime = millis();
  uint32_t lastFlowTime = startTime;
  setPump(color, FAST_SPEED);  // đánh thức driver, tính giờ khởi động một lần cho cả lượt bơm này

  while (pumped[color] < target - stopEarly) {
    if (mustStop()) return false;

    float left = target - pumped[color];
    // Bơm từng nhịp mà cân mãi không tăng thì quay liền, thà dư chút ít còn hơn đứng im
    bool stuck = millis() - lastFlowTime > NO_FLOW_MS / 3;
    bool turning = left > SLOW_WHEN_LEFT || stuck || (millis() - startTime) % PULSE_MS < PULSE_ON_MS;
    analogWrite(PUMP_PIN[color], turning ? FAST_SPEED : 0);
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
  int seconds = stirSeconds;
  if (seconds == 0) return true;
  setStir(true);
  logLine("GPIO%d BẬT: khuấy %d giây", STIR_PIN, seconds);
  return waitMs(seconds * 1000);
}

// Quay thử một động cơ, ví dụ lúc vừa ráp dây. Không cần cân, khay, mức màu hay hiệu chuẩn, và không ghi vào lịch sử.
void runMotorTest() {
  int motor = job.testMotor - 1;
  logLine("Thử động cơ: %s, %.0f giây", motor < 3 ? PAINT_NAME[motor] : "khuấy", job.testSeconds);
  state = "TEST";
  if (motor < 3) setPump(motor, FAST_SPEED);
  else setStir(true);
  uint32_t start = millis();
  while (millis() - start < job.testSeconds * 1000 && !stopRequested) {
    esp_task_wdt_reset();
    if (driverFailing()) {
      errorText = "Driver qua tai";
      break;
    }
    vTaskDelay(pdMS_TO_TICKS(20));
  }
  allMotorsOff();
  logLine("Tắt động cơ thử. %s", errorText);
  state = errorText[0] == '\0' ? "IDLE" : "ERROR";
}

void controlTask(void *) {
  esp_task_wdt_add(NULL);  // task này treo thì ESP32 khởi động lại, driver ngủ, bơm tắt
  for (;;) {
    esp_task_wdt_reset();
    if (!xQueueReceive(commandQueue, &job, pdMS_TO_TICKS(HANG_MS / 3))) continue;  // chưa có lệnh

    setCpuFrequencyMhz(CPU_BUSY_MHZ);
    forgetDriverFault();
    if (job.testMotor > 0) {
      for (int i = 0; i < 3; i++) pumped[i] = 0;
      errorText = "";
      runMotorTest();
      busy = false;
      setCpuFrequencyMhz(CPU_IDLE_MHZ);
      continue;
    }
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

// Đưa lệnh vào hàng đợi nếu máy đang rảnh. Xem "busy" và đặt "busy" trong cùng một khóa,
// để hai lệnh đến cùng lúc không cùng thấy máy rảnh.
const char *enqueue(const Command &command) {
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

// Gửi lệnh cho controlTask. Trả về lý do từ chối, hoặc chuỗi rỗng nếu nhận.
// Web kiểm tra rồi, server kiểm tra rồi, ở đây vẫn kiểm tra lại: máy là nơi cuối cùng trước khi bơm.
const char *startJob(const Command &command) {
  if (!calib.ready) return "Chua hieu chuan";
  float total = 0;
  for (float gram : command.target) {
    if (!(gram >= 0)) return "Cong thuc sai";
    total += gram;
  }
  if (scaleLost()) return NO_SCALE;
  if (total < MIN_BATCH_GRAM - 0.5 || total > MAX_BATCH_GRAM + 0.5) return "Co me 5-300 g";
  if (trayMissing()) return "Chua dat khay";
  // Khay còn màu vẫn pha tiếp được vì mẻ nào cũng trừ bì lại, miễn là không tràn
  if (weight - calib.trayGram + total > MAX_TRAY_GRAM) return "Khay con mau";

  if (freeSlot() < 0) return "Day bo nho";  // 40 mẻ chưa gửi được: pha nữa thì mất kết quả
  return enqueue(command);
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
  if (scaleLost()) return NO_SCALE;

  bool zero = strcmp(step, "zero") == 0, known = strcmp(step, "weight") == 0, tray = strcmp(step, "tray") == 0;
  float raw = 0, spread = 0;
  if (zero || known || tray) {
    raw = averageRaw(spread);
    if (scaleLost()) return NO_SCALE;  // mất số giữa chừng: trung bình vừa rồi là của số cũ
  }

  if (zero) {  // 1. bàn cân để trống
    calib.scaleZero = raw;

  } else if (known) {  // 2. đặt vật đã biết nặng bao nhiêu gam
    if (!(gram >= 10 && gram <= 5000)) return "So gam sai";
    float change = raw - calib.scaleZero;
    // Load cell từ 1 đến 20 kg cho từ khoảng 100 đơn vị mỗi gam trở lên. Dưới 20 là đứt dây, hoặc chưa đặt vật
    if (fabs(change) < gram * 20) return "Can khong doi so";
    if (spread > fabs(change) * 0.05) return "Can dang rung";
    calib.scalePerGram = change / gram;  // âm cũng được: hai dây của cân nối ngược

  } else if (tray) {  // 3. đặt khay rỗng và thanh khuấy
    float trayGram = (raw - calib.scaleZero) / calib.scalePerGram;
    if (spread > fabs(calib.scalePerGram) * 3) return "Can dang rung";
    if (trayGram < TRAY_MIN_GRAM) return "Khay qua nhe";
    calib.trayGram = trayGram;
    calib.ready = true;

  } else if (strcmp(step, "bottle") == 0) {  // 4. chai đầy chứa bao nhiêu gam
    if (!(gram >= 10 && gram <= 5000)) return "So gam sai";
    calib.gramPerPercent[color] = gram / 100;

  } else if (strcmp(step, "pump") == 0) {  // 5. bơm thử 30 g để đo phần chảy thêm sau khi tắt
    Command command = {};
    strlcpy(command.id, id, sizeof(command.id));
    snprintf(command.name, sizeof(command.name), "Chinh bom %c", "CMY"[color]);
    command.target[color] = CALIBRATE_GRAM;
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
// Máy mới chưa biết Wi-Fi nào, nên tự phát một mạng Wi-Fi riêng. Tên mạng và mật khẩu của mỗi máy cố định,
// in ra Serial để chép lên nhãn dán trên máy. Dùng điện thoại vào mạng đó, mở http://192.168.4.1,
// nhập Wi-Fi nhà và dán mã cài đặt lấy từ web.
// Muốn vào lại (đổi Wi-Fi, đổi server): giữ nút BOOT trên board ESP32 3 giây rồi thả.

bool setupAsked = false;  // vừa giữ nút BOOT
char setupWifi[16];       // tên mạng máy phát ra
char setupPass[12];
WebServer setupSite(80);

// Bấm Lưu thì máy thử nối Wi-Fi ngay, nối được mới lưu: máy không có màn hình để báo sai mật khẩu.
// Lúc thử, sóng của máy có thể đổi kênh làm điện thoại rớt mạng vài giây, nên không bắt trình duyệt đứng chờ
// một câu trả lời, mà hiện trang "đang thử" rồi tự hỏi lại đến khi có kết quả.
enum SetupStep { ASKING, TRYING, SAVED };
SetupStep setupStep = ASKING;
String setupMessage;       // lỗi hoặc kết quả, hiện trên trang
String setupJson;          // mã cài đặt đã ghép Wi-Fi, đang chờ thử
String wifiOptions;        // các Wi-Fi quét được, dạng thẻ <option>
bool resultSeen = false;   // người dùng đã thấy trang kết quả

const char PAGE_START[] = R"(<!doctype html><html lang="vi"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>Cài đặt COLMIX</title>
<style>body{font:17px system-ui;max-width:420px;margin:24px auto;padding:0 16px;color:#24332c}
label{display:block;margin:16px 0 4px}input,textarea,button{font:inherit;width:100%;box-sizing:border-box;padding:11px;
border:1px solid #b9c2b6;border-radius:10px}button{margin-top:20px;background:#476a58;color:#fff;border:0}
.row{display:flex;gap:10px;align-items:start}.row input{width:22px;height:22px;flex:none}</style>
<h1>Cài đặt COLMIX</h1>)";

// Trang tự hỏi lại mỗi 2 giây. Rớt mạng thì fetch lỗi, bỏ qua và hỏi tiếp.
const char WAIT_PAGE[] = R"(<p role="status"><b>Đang thử nối Wi-Fi, chờ khoảng 20 giây.</b></p>
<p>Điện thoại rớt khỏi Wi-Fi của máy thì nối lại vào đó, rồi mở lại http://192.168.4.1.</p>
<script>setInterval(()=>fetch('/xong').then(r=>r.text()).then(t=>{if(t==='1')location.replace('/')}).catch(()=>{}),2000)</script></html>)";

// Tên Wi-Fi xung quanh do người lạ đặt, có thể chứa mã HTML.
String escapeHtml(const char *text) {
  String safe;
  for (const char *c = text; *c; c++) {
    if (*c == '&') safe += "&amp;";
    else if (*c == '<') safe += "&lt;";
    else if (*c == '>') safe += "&gt;";
    else if (*c == '"') safe += "&quot;";
    else safe += *c;
  }
  return safe;
}

void sendSetupPage(const char *wifi) {
  String page = PAGE_START;
  if (setupStep == TRYING) {
    page += WAIT_PAGE;
  } else if (setupStep == SAVED) {
    page += "<p role=\"status\"><b>";
    page += setupMessage;
    page += "</b></p></html>";
    resultSeen = true;
  } else {
    // Đã có mã rồi thì được để trống, để chỉ đổi Wi-Fi
    page += "<p role=\"alert\"><b>";
    page += setupMessage;
    page += "</b></p><form method=\"post\"><label for=\"w\">Tên Wi-Fi (loại 2,4 GHz), chọn hoặc gõ</label>"
            "<input id=\"w\" name=\"wifi\" list=\"l\" maxlength=\"32\" required autocapitalize=\"none\" autocomplete=\"off\" value=\"";
    page += escapeHtml(wifi);
    page += "\"><datalist id=\"l\">";
    page += wifiOptions;
    page += "</datalist><label for=\"p\">Mật khẩu Wi-Fi</label>"
            "<input id=\"p\" name=\"pass\" maxlength=\"63\" autocapitalize=\"none\" autocomplete=\"off\"><label for=\"c\">Mã cài đặt";
    page += hasSetup() ? " (để trống nếu chỉ đổi Wi-Fi)</label><textarea id=\"c\" name=\"code\" rows=\"6\"></textarea>"
                       : "</label><textarea id=\"c\" name=\"code\" rows=\"6\" required></textarea>";
    page += "<label class=\"row\"><input type=\"checkbox\" name=\"skip\" value=\"1\"><span>Lưu luôn, không thử nối. "
            "Dùng khi máy sẽ đặt ở nơi khác.</span></label><button>Lưu</button></form></html>";
  }
  setupSite.send(200, "text/html; charset=utf-8", page.c_str());
}

// Ghép Wi-Fi vào mã cài đặt, để ở setupJson, chưa lưu. Trả về lý do không được, hoặc chuỗi rỗng.
const char *joinSetup(const char *wifi, const char *pass, const char *code) {
  size_t length = strlen(pass);
  if (wifi[0] == '\0') return "Chưa nhập tên Wi-Fi.";
  if (length > 0 && length < 8) return "Mật khẩu Wi-Fi phải từ 8 ký tự.";
  String old = setupFlash.getString("json", "");
  JsonDocument doc;
  if (deserializeJson(doc, code[0] == '\0' ? old.c_str() : code)) return "Mã cài đặt không đúng, hãy chép lại cả đoạn.";
  doc["wifi"] = wifi;
  doc["wifiPass"] = pass;
  static char joined[sizeof(setupText)];
  if (measureJson(doc) >= sizeof(joined)) return "Mã cài đặt quá dài.";
  serializeJson(doc, joined, sizeof(joined));
  static Setup checked;  // static vì 1,4 KB là quá nhiều cho ngăn xếp
  if (!parseSetup(joined, checked)) return "Mã cài đặt thiếu thông tin, hãy chép lại cả đoạn.";
  setupJson = joined;
  return "";
}

void finishSetup(const char *message) {
  if (saveSetup(setupJson.c_str())) {
    setupMessage = message;
    setupStep = SAVED;
  } else {
    setupMessage = "Không ghi được vào bộ nhớ của máy, hãy thử lại.";
    setupStep = ASKING;
  }
}

// Phục vụ trang web trong lúc chờ. Dừng sớm khi điều kiện đúng.
template <class Condition>
bool serveUntil(uint32_t duration, Condition done) {
  uint32_t start = millis();
  while (millis() - start < duration) {
    if (done()) return true;
    setupSite.handleClient();
    vTaskDelay(pdMS_TO_TICKS(10));
  }
  return done();
}

void trySetup() {
  static Setup trial;
  parseSetup(setupJson.c_str(), trial);
  serveUntil(1000, [] { return false; });  // để trình duyệt nhận xong trang "đang thử" trước khi sóng đổi kênh
  logLine("Đang thử nối Wi-Fi");
  WiFi.begin(trial.wifiName, trial.wifiPass);
  if (!serveUntil(20000, [] { return WiFi.status() == WL_CONNECTED; })) {
    bool notFound = WiFi.status() == WL_NO_SSID_AVAIL;
    WiFi.disconnect();
    logLine("Thử Wi-Fi không được, chưa lưu");
    setupMessage = notFound ? "Không thấy Wi-Fi tên này. Kiểm tra tên, và Wi-Fi phải là loại 2,4 GHz."
                            : "Không nối được Wi-Fi. Kiểm tra lại mật khẩu, hoặc đưa máy lại gần router.";
    setupStep = ASKING;
    return;
  }
  // Server tắt không phải là lỗi của Wi-Fi, nên vẫn lưu, chỉ nhắc
  static WiFiClientSecure probe;
  probe.setCACert(trial.ca);
  probe.setHandshakeTimeout(10);
  bool reached = probe.connect(trial.host, trial.port);
  probe.stop();
  logLine(reached ? "Đã thử: nối được Wi-Fi và server" : "Đã thử: nối được Wi-Fi, chưa tới được server");
  finishSetup(reached ? "Đã lưu. Wi-Fi và server đều nối được. Khoảng một phút nữa máy hiện Trực tuyến trên web."
                      : "Đã lưu, Wi-Fi nối được nhưng chưa tới được server. Kiểm tra server đang chạy và cùng mạng. Máy sẽ tự thử lại.");
}

// Quét một lần lúc mở trang. Quét lại khi có người đang dùng thì họ bị rớt mạng.
void scanWifi() {
  int count = WiFi.scanNetworks();
  wifiOptions = "";
  for (int i = 0; i < count && i < 20; i++) {
    String name = WiFi.SSID(i);
    if (name.length() == 0) continue;  // mạng ẩn tên
    String option = "<option value=\"";
    option += escapeHtml(name.c_str());
    option += "\">";
    if (strstr(wifiOptions.c_str(), option.c_str()) == nullptr) wifiOptions += option;  // một mạng có thể có nhiều trạm phát
  }
}

// Chạy thay cho phần MQTT đến khi cài đặt xong thì khởi động lại.
void runSetupSite() {
  WiFi.mode(WIFI_AP_STA);  // vừa phát Wi-Fi riêng, vừa thử nối Wi-Fi nhà được. Bật sóng rồi số ngẫu nhiên mới tốt
  strlcpy(setupWifi, setupFlash.getString("apName", "").c_str(), sizeof(setupWifi));
  strlcpy(setupPass, setupFlash.getString("apPass", "").c_str(), sizeof(setupPass));
  if (setupWifi[0] == '\0' || setupPass[0] == '\0') {  // lần bật đầu tiên
    snprintf(setupWifi, sizeof(setupWifi), "COLMIX-%04X", (unsigned)(esp_random() & 0xFFFF));
    snprintf(setupPass, sizeof(setupPass), "%08u", (unsigned)(esp_random() % 100000000));
    setupFlash.putString("apName", setupWifi);
    setupFlash.putString("apPass", setupPass);
  }
  scanWifi();
  WiFi.softAP(setupWifi, setupPass);

  setupSite.on("/", HTTP_GET, [] { sendSetupPage(""); });
  setupSite.on("/xong", HTTP_GET, [] { setupSite.send(200, "text/plain", setupStep == TRYING ? "0" : "1"); });
  setupSite.on("/", HTTP_POST, [] {
    String wifi = setupSite.arg("wifi");
    if (setupStep == ASKING) {
      setupMessage = joinSetup(wifi.c_str(), setupSite.arg("pass").c_str(), setupSite.arg("code").c_str());
      if (setupMessage.length() == 0) {
        if (setupSite.arg("skip") == "1") finishSetup("Đã lưu, chưa thử nối. Mang máy tới nơi đặt rồi xem máy có Trực tuyến trên web không.");
        else setupStep = TRYING;
      }
    }
    sendSetupPage(wifi.c_str());
  });
  setupSite.begin();
  logLine("Trang cài đặt đang mở, tên Wi-Fi và mật khẩu ghi trên nhãn của máy");
  // Chỉ in ra cáp USB, không qua logLine: nhật ký được gửi lên web
  Serial.printf("Ghi lên nhãn: Wi-Fi %s, mật khẩu %s\n", setupWifi, setupPass);

  while (setupStep != SAVED) {
    if (setupStep == TRYING) trySetup();
    setupSite.handleClient();
    vTaskDelay(pdMS_TO_TICKS(10));
  }
  serveUntil(60000, [] { return resultSeen; });  // chờ người dùng thấy kết quả rồi mới tắt trang
  serveUntil(2000, [] { return false; });        // cho trình duyệt nhận xong
  while (busy) vTaskDelay(pdMS_TO_TICKS(100));
  ESP.restart();
}

// Cách thứ hai, dùng cáp USB: dán nguyên mã cài đặt vào Serial Monitor rồi Enter.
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

void handleMotorTest(JsonDocument &doc) {
  Command command = {};
  strlcpy(command.id, doc["commandId"] | "", sizeof(command.id));
  strlcpy(command.name, "Thu dong co", sizeof(command.name));
  int motor = doc["motor"] | 0;
  command.testMotor = motor;
  command.testSeconds = doc["seconds"] | 0.0f;
  bool valid = motor >= 1 && motor <= 4 && command.testSeconds > 0 && command.testSeconds <= MAX_TEST_SECONDS;
  replyTo(command.id, valid ? enqueue(command) : "Lenh la");
}

void handleCalibrate(JsonDocument &doc) {
  const char *id = doc["commandId"] | "";
  if (doc["step"] == "stir") return replyTo(id, setStirSeconds(doc["seconds"] | -1));  // đang pha cũng đổi được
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
  if (doc["action"] == "motor") handleMotorTest(doc);
#if MO_PHONG
  if (doc["action"] == "tray") moveSimTray(doc["step"] | "");
#endif
}

const char *trayState() {
  if (trayMissing()) return "MISSING";
  return trayDirty() ? "DIRTY" : "CLEAN";
}

const char *trayText() {
  if (!scaleSeen) return "chưa nhận được số từ Nano";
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
  doc["stirSeconds"] = stirSeconds;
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

    if (mqtt.connected()) {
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

// ==================== 9. SETUP VÀ LOOP ====================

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
  Serial1.begin(NANO_BAUD, SERIAL_8N1, NANO_RX, -1);  // chỉ nghe, không gửi
  pinMode(DRIVER_SLEEP, OUTPUT);
  digitalWrite(DRIVER_SLEEP, LOW);
  for (int pin : PUMP_PIN) pinMode(pin, OUTPUT);
  pinMode(STIR_PIN, OUTPUT);
  pinMode(DRIVER_FAULT, INPUT_PULLUP);
  attachInterrupt(digitalPinToInterrupt(DRIVER_FAULT), onDriverFault, FALLING);
  pinMode(BOOT_BUTTON, INPUT_PULLUP);
  allMotorsOff();
  setCpuFrequencyMhz(CPU_IDLE_MHZ);

  loadSetup();
  loadCalibration();
  loadResults();
  resultLock = xSemaphoreCreateMutex();
  logLock = xSemaphoreCreateMutex();
  jobLock = xSemaphoreCreateMutex();
  setupAsked = setupFlash.getInt("ask", 0);
  if (setupAsked) setupFlash.remove("ask");  // chỉ một lần: tắt bật lại máy là về như cũ
#if !MO_PHONG
  fixMissingMac();
#endif
  commandQueue = xQueueCreate(1, sizeof(Command));

  esp_task_wdt_config_t watchdog = {};
  watchdog.timeout_ms = HANG_MS;
  watchdog.trigger_panic = true;
  if (esp_task_wdt_reconfigure(&watchdog) != ESP_OK) esp_task_wdt_init(&watchdog);

  // Tham số: hàm, tên, bộ nhớ, -, độ ưu tiên, -, lõi CPU
  xTaskCreatePinnedToCore(controlTask, "control", 4096, NULL, 3, NULL, 1);
  xTaskCreatePinnedToCore(sensorTask, "sensor", 4096, NULL, 2, NULL, 1);
  xTaskCreatePinnedToCore(mqttTask, "mqtt", 12288, NULL, 1, NULL, 0);
}

// Giữ nút BOOT 3 giây rồi thả: khởi động lại vào trang cài đặt.
// Chờ thả tay mới khởi động lại, vì ESP32 bật lên mà BOOT đang bị giữ thì có thể vào chế độ nạp code.
void checkBootButton() {
  static uint32_t downSince = 0;
  if (digitalRead(BOOT_BUTTON) == LOW) {
    if (downSince == 0) downSince = millis();
    return;
  }
  bool heldLong = downSince != 0 && millis() - downSince >= 3000;
  downSince = 0;
  if (!heldLong || busy) return;
  setupFlash.putInt("ask", 1);
  logLine("Giữ nút BOOT: khởi động lại vào trang cài đặt");
  delay(200);
  ESP.restart();
}

void loop() {
  checkBootButton();
  readSetupFromSerial();
  delay(50);
}
