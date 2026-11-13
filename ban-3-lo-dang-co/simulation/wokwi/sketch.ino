/*
  MÁY PHA MÀU IoT - ESP32 (Arduino + FreeRTOS), bản mô phỏng Wokwi

  Quy trình một mẻ:
    kiểm tra mức màu -> trừ bì -> bơm T -> bơm D -> bơm L -> khuấy -> xong

  Có 3 task chạy song song, cộng với loop():
    controlTask  chạy quy trình pha, bật/tắt bơm        (ưu tiên cao nhất)
    sensorTask   đọc cân và 3 cảm biến mức màu
    mqttTask     giữ Wi-Fi/MQTT, nhận lệnh, gửi trạng thái
    loop()       nút bấm và LCD

  Thứ tự trong file:
    1. Cấu hình   2. Dữ liệu dùng chung   3. Lưu kết quả vào flash
    4. Cảm biến   5. Điều khiển           6. MQTT
    7. Nút bấm và LCD                     8. setup() và loop()

  Khác với máy thật: LED thay cho bơm, và lượng màu bơm ra là giả lập (xem readScale).
*/
#include <WiFi.h>
#include <PubSubClient.h>
#include <ArduinoJson.h>
#include <LiquidCrystal_I2C.h>
#include <Preferences.h>

// ==================== 1. CẤU HÌNH ====================

const char *WIFI_SSID = "Wokwi-GUEST";
const char *WIFI_PASS = "";
const char *MQTT_HOST = "broker.hivemq.com";
const int MQTT_PORT = 1883;
#define TOPIC "phamau-k7q2x9/01"  // phải trùng với TOPIC của server

// Mảng 3 phần tử luôn theo thứ tự: T (xanh trời), D (màu da), L (xanh lá cây)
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
const float STOP_EARLY = 1.2;       // ngắt sớm 1,2 gam

const uint32_t NO_FLOW_MS = 3000;   // bơm 3 giây mà cân không tăng -> báo lỗi
const uint32_t SETTLE_MS = 2000;    // chờ cân đứng yên
const uint32_t STIR_MS = 15000;

const float GRAM_PER_PERCENT = 7.8;    // ô 68 x 68 mm, cao 17 cm: đầy là khoảng 780 gam
const float RESERVE_GRAM = 50;         // luôn chừa lại để ống không hút phải không khí
const float HX711_PER_GRAM = 0.42;     // load cell 5 kg của Wokwi; máy thật phải hiệu chuẩn lại

// Tiết kiệm điện: lúc rảnh thì đo và gửi thưa hơn
const uint32_t SEND_BUSY_MS = 500;
const uint32_t SEND_IDLE_MS = 5000;
const uint32_t SENSOR_BUSY_MS = 50;
const uint32_t SENSOR_IDLE_MS = 200;
const uint32_t LCD_OFF_MS = 60000;
const int CPU_BUSY_MHZ = 240;
const int CPU_IDLE_MHZ = 80;           // mức thấp nhất mà Wi-Fi vẫn chạy

// ==================== 2. DỮ LIỆU DÙNG CHUNG ====================

// Lệnh pha một mẻ, đến từ web hoặc từ nút bấm
struct Command {
  char id[24];
  char name[17];
  float target[3];  // số gam cần bơm
};

const Command PRESETS[] = {
  {"", "Xanh ngoc", {52.5, 45, 52.5}},
  {"", "Xanh khoi", {105, 45, 0}},
  {"", "Xanh la", {0, 45, 105}},
  {"", "Xanh com", {0, 90, 60}},
  {"", "Vang rom", {0, 127.5, 22.5}},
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
volatile int level[3] = {0, 0, 0};     // mức màu còn lại, %
int pumpSpeed[3] = {0, 0, 0};

QueueHandle_t commandQueue;  // chuyển lệnh sang controlTask
WiFiClient wifiClient;
PubSubClient mqtt(wifiClient);
LiquidCrystal_I2C lcd(0x27, 20, 4);
Preferences flash;

// ==================== 3. LƯU KẾT QUẢ VÀO FLASH ====================
// Mỗi mẻ được lưu lại cho đến khi server xác nhận đã nhận,
// nên mất mạng hay mất điện cũng không mất lịch sử.

struct Result {
  char id[24];
  char name[17];
  char state[12];
  char error[20];
  float pumped[3];
  float target[3];
  uint32_t endedAt;  // giờ Unix lấy từ Internet
};

const int MAX_RESULTS = 20;
Result results[MAX_RESULTS];  // cũ nhất ở vị trí 0
int resultCount = 0;
SemaphoreHandle_t resultLock;  // tránh hai task sửa danh sách cùng lúc

void loadResults() {
  flash.begin("results");
  resultCount = flash.getInt("count", 0);
  flash.getBytes("list", results, sizeof(results));
}

void writeResults() {
  flash.putBytes("list", results, sizeof(results));
  flash.putInt("count", resultCount);
}

void removeOldestResult() {
  for (int i = 1; i < resultCount; i++) results[i - 1] = results[i];
  resultCount--;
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
void saveJobStart() {
  xSemaphoreTake(resultLock, portMAX_DELAY);
  if (resultCount == MAX_RESULTS) removeOldestResult();
  results[resultCount] = makeResult("POWER_LOSS");
  resultCount++;
  writeResults();
  xSemaphoreGive(resultLock);
}

// Mẻ kết thúc bình thường thì ghi đè bằng kết quả thật.
void saveJobEnd() {
  xSemaphoreTake(resultLock, portMAX_DELAY);
  results[resultCount - 1] = makeResult(state);
  writeResults();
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

// CHỈ CÓ TRONG MÔ PHỎNG: tính số gam màu đã chảy ra từ tốc độ bơm.
// Dòng chảy tăng/giảm từ từ, nên tắt bơm rồi màu vẫn chảy thêm một chút như thật.
float simulatedPaint(float seconds) {
  static float total = 0;
  static float flow[3] = {0, 0, 0};  // gam/giây
  bool clogged = digitalRead(CLOG_SWITCH);
  for (int i = 0; i < 3; i++) {
    float targetFlow = pumpSpeed[i] / 255.0 * 10;  // nhanh nhất 10 gam/giây
    if (clogged) targetFlow = 0;
    flow[i] += (targetFlow - flow[i]) * min(1.0f, seconds / 0.3f);
    total += flow[i] * seconds;
  }
  return total;
}

// Số gam trên cân. Làm máy thật thì bỏ phần "+ simulatedPaint(...)".
float readScale(float seconds) {
  static float loadCell = 0;
  bool newData = digitalRead(HX711_DATA) == LOW;
  if (newData) loadCell = readHx711() / HX711_PER_GRAM;
  return loadCell + simulatedPaint(seconds);
}

// Mức màu còn lại (%). Cảm biến ở trên nhìn xuống: 3 cm là đầy, 20 cm là cạn.
int readLevel(int color) {
  digitalWrite(TRIG_PIN[color], HIGH);
  delayMicroseconds(10);
  digitalWrite(TRIG_PIN[color], LOW);
  float cm = pulseIn(ECHO_PIN[color], HIGH, 30000) / 58.0;
  int percent = (20 - cm) / 17 * 100;
  return constrain(percent, 0, 100);
}

void sensorTask(void *) {
  uint32_t lastRead = millis();
  int count = 0;
  int color = 0;
  for (;;) {
    uint32_t now = millis();
    weight = readScale((now - lastRead) / 1000.0);
    lastRead = now;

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

const char *const PUMP_STATE[3] = {"PUMP_T", "PUMP_D", "PUMP_L"};
const char *const LOW_ERROR[3] = {"Thieu xanh troi", "Thieu mau da", "Thieu xanh cay"};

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

// Chờ, nhưng bấm Dừng thì thoát ngay.
bool waitMs(uint32_t duration) {
  uint32_t start = millis();
  while (millis() - start < duration) {
    if (stopPressed()) return false;
    vTaskDelay(pdMS_TO_TICKS(20));
  }
  return true;
}

bool checkLevels() {
  if (!waitMs(1000)) return false;  // lúc rảnh đo thưa, nên chờ đo lại đủ 3 ô
  for (int i = 0; i < 3; i++) {
    if (job.target[i] == 0) continue;  // mẻ này không dùng màu này
    float available = level[i] * GRAM_PER_PERCENT;
    if (available < job.target[i] + RESERVE_GRAM) {
      errorText = LOW_ERROR[i];
      return false;
    }
  }
  return true;
}

bool pumpColor(int color) {
  float target = job.target[color];
  if (target == 0) return true;  // mẻ này không dùng màu này
  // Lượng nhỏ thì bơm chưa kịp chảy mạnh, nên màu chảy thêm cũng ít hơn
  float stopEarly = min(STOP_EARLY, target * 0.6f);

  state = PUMP_STATE[color];
  float startWeight = weight;
  float lastWeight = weight;       // để phát hiện cân không tăng
  uint32_t lastFlowTime = millis();

  while (pumped[color] < target - stopEarly) {
    if (stopPressed()) return false;

    float left = target - pumped[color];
    setPump(color, left > SLOW_WHEN_LEFT ? FAST_SPEED : SLOW_SPEED);
    vTaskDelay(pdMS_TO_TICKS(20));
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
  pumped[color] = weight - startWeight;  // tính cả phần chảy thêm
  return ok;
}

bool runJob() {
  state = "CHECK";
  if (!checkLevels()) return false;

  state = "TARE";
  if (!waitMs(1000)) return false;
  emptyWeight = weight;

  for (int i = 0; i < 3; i++) {
    if (!pumpColor(i)) return false;
  }

  state = "STIR";  // khuấy sau cùng, vì rung làm cân đọc sai
  digitalWrite(STIR_PIN, HIGH);
  return waitMs(STIR_MS);
}

void controlTask(void *) {
  for (;;) {
    xQueueReceive(commandQueue, &job, portMAX_DELAY);  // ngủ đến khi có lệnh

    setCpuFrequencyMhz(CPU_BUSY_MHZ);
    for (int i = 0; i < 3; i++) pumped[i] = 0;
    errorText = "";
    stopRequested = false;
    emptyWeight = weight;
    saveJobStart();

    bool ok = runJob();
    allMotorsOff();

    if (ok) state = "DONE";
    else if (errorText[0] != '\0') state = "ERROR";
    else state = "STOPPED";

    Serial.printf("[%s] %s T=%.1f D=%.1f L=%.1f %s\n", job.name, state, pumped[0], pumped[1], pumped[2], errorText);
    saveJobEnd();
    setCpuFrequencyMhz(CPU_IDLE_MHZ);
  }
}

// Gửi lệnh cho controlTask. Đang pha thì bỏ qua, nên bấm hai lần chỉ pha một mẻ.
void startJob(const Command &command) {
  if (busy) return;
  busy = true;
  xQueueSend(commandQueue, &command, 0);
}

// ==================== 6. MQTT ====================

uint32_t lastResultSent = 0;

void handleMix(JsonDocument &doc) {
  Command command = {};
  strlcpy(command.id, doc["commandId"] | "", sizeof(command.id));
  strlcpy(command.name, doc["label"] | "", sizeof(command.name));
  if (strcmp(command.id, job.id) == 0) return;  // MQTT QoS 1 có thể gửi trùng

  float total = doc["totalGram"];
  float t = doc["t"], d = doc["d"], l = doc["l"];  // phần trăm
  command.target[0] = total * t / 100;
  command.target[1] = total * d / 100;
  command.target[2] = total * l / 100;
  startJob(command);
}

// Server báo đã lưu kết quả vào database, xóa khỏi flash được rồi.
void handleAck(JsonDocument &doc) {
  const char *id = doc["commandId"] | "";
  xSemaphoreTake(resultLock, portMAX_DELAY);
  if (resultCount > 0 && strcmp(id, results[0].id) == 0) {
    removeOldestResult();
    writeResults();
    lastResultSent = 0;  // để gửi ngay kết quả kế tiếp
  }
  xSemaphoreGive(resultLock);
}

void onMessage(char *, byte *payload, unsigned int length) {
  JsonDocument doc;
  deserializeJson(doc, payload, length);
  if (doc["action"] == "mix") handleMix(doc);
  if (doc["action"] == "stop") stopRequested = true;
  if (doc["action"] == "ack") handleAck(doc);
}

void sendJson(const char *topic, JsonDocument &doc) {
  char text[512];
  serializeJson(doc, text);
  mqtt.publish(topic, text);
}

void sendTelemetry() {
  JsonDocument doc;
  doc["commandId"] = job.id;
  doc["label"] = job.name;
  doc["state"] = state;
  doc["error"] = errorText;
  doc["weight"] = weight - emptyWeight;
  for (int i = 0; i < 3; i++) {
    doc["gram"][i] = pumped[i];
    doc["target"][i] = job.target[i];
    doc["level"][i] = level[i];
  }
  sendJson(TOPIC "/telemetry", doc);
}

// Gửi kết quả cũ nhất, 3 giây một lần, cho đến khi server xác nhận.
void sendOldestResult() {
  xSemaphoreTake(resultLock, portMAX_DELAY);
  Result r = results[0];
  int waiting = resultCount;
  if (busy) waiting--;  // bản ghi cuối là của mẻ đang pha, chưa gửi
  xSemaphoreGive(resultLock);

  if (waiting <= 0) return;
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
  sendJson(TOPIC "/result", doc);
}

void connectMqtt() {
  String clientId = "phamau-" + String((uint32_t)esp_random(), HEX);
  // Last Will: ESP32 mất kết nối đột ngột thì broker tự gửi "offline" thay nó
  bool ok = mqtt.connect(clientId.c_str(), TOPIC "/status", 1, true, "offline");
  if (!ok) {
    vTaskDelay(pdMS_TO_TICKS(2000));  // chờ rồi vòng sau thử lại
    return;
  }
  mqtt.publish(TOPIC "/status", "online", true);
  mqtt.subscribe(TOPIC "/cmd", 1);
  Serial.println("MQTT OK");
}

void mqttTask(void *) {
  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASS);
  WiFi.setAutoReconnect(true);
  WiFi.setSleep(true);  // Wi-Fi chợp mắt giữa các lần nhận sóng để đỡ tốn điện
  configTime(0, 0, "pool.ntp.org");
  mqtt.setServer(MQTT_HOST, MQTT_PORT);
  mqtt.setCallback(onMessage);
  mqtt.setBufferSize(768);

  uint32_t lastSent = 0;
  const char *lastState = "";
  for (;;) {
    if (WiFi.status() == WL_CONNECTED && !mqtt.connected()) connectMqtt();

    mqttOnline = mqtt.connected();
    if (mqttOnline) {
      mqtt.loop();  // nhận tin mới, gọi onMessage()
      sendOldestResult();

      // Đổi trạng thái thì gửi ngay, còn lại gửi theo chu kỳ
      uint32_t period = busy ? SEND_BUSY_MS : SEND_IDLE_MS;
      if (state != lastState || millis() - lastSent > period) {
        lastSent = millis();
        lastState = state;
        sendTelemetry();
      }
    }
    vTaskDelay(pdMS_TO_TICKS(20));
  }
}

// ==================== 7. NÚT BẤM VÀ LCD ====================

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
  printLine(1, hasError ? errorText : state);

  snprintf(text, sizeof(text), "T%.0f D%.0f L%.0f g", pumped[0], pumped[1], pumped[2]);
  printLine(2, text);

  snprintf(text, sizeof(text), "Muc %d/%d/%d%%", level[0], level[1], level[2]);
  printLine(3, text);
}

void setBacklight(bool on) {
  static bool isOn = true;
  if (on == isOn) return;
  isOn = on;
  if (on) lcd.backlight();
  else lcd.noBacklight();
}

// ==================== 8. SETUP VÀ LOOP ====================

void setup() {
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
  for (int i = 0; i < 3; i++) level[i] = readLevel(i);

  loadResults();
  resultLock = xSemaphoreCreateMutex();
  commandQueue = xQueueCreate(1, sizeof(Command));

  // Tham số: hàm, tên, bộ nhớ, -, độ ưu tiên, -, lõi CPU
  xTaskCreatePinnedToCore(controlTask, "control", 4096, NULL, 3, NULL, 1);
  xTaskCreatePinnedToCore(sensorTask, "sensor", 4096, NULL, 2, NULL, 1);
  xTaskCreatePinnedToCore(mqttTask, "mqtt", 8192, NULL, 1, NULL, 0);
}

void loop() {
  static bool selectWasDown = false;
  static bool startWasDown = false;
  static uint32_t lastActive = 0;
  static uint32_t lastLcdUpdate = 0;

  if (justPressed(BUTTON_SELECT, selectWasDown)) {
    selectedPreset = (selectedPreset + 1) % PRESET_COUNT;
    lastActive = millis();
  }
  if (justPressed(BUTTON_START, startWasDown)) {
    Command command = PRESETS[selectedPreset];
    snprintf(command.id, sizeof(command.id), "local-%08x", (unsigned)esp_random());
    startJob(command);
    lastActive = millis();
  }

  if (busy) lastActive = millis();
  setBacklight(millis() - lastActive < LCD_OFF_MS);

  if (millis() - lastLcdUpdate > 300) {
    lastLcdUpdate = millis();
    updateLcd();
  }
  delay(50);  // đủ để chống dội nút
}
