/*
  COLMIX - Arduino Nano: chỉ đọc cân và ba cảm biến mức rồi gửi số sang ESP32.
  Nano không đổi ra gam và không quyết định gì, mọi việc đó nằm ở esp32/sketch.ino.

  Mỗi lần cân có số mới thì gửi một dòng, khoảng 10 dòng/giây:
    <số thô của HX711> <cảm biến 0-2> <micro giây dội về>*<mã kiểm tra>
    ví dụ: 301250 1 870*0B
  Cảm biến 0, 1, 2 là chai C, M, Y. Không có sóng dội về thì gửi 0.
  Mã kiểm tra là XOR mọi ký tự trước dấu *, viết bằng hai chữ số hex.

  Cân hỏng hay đứt dây thì không có số mới, nên không gửi gì. ESP32 thấy im lặng thì tắt bơm.
  Cùng một dòng được gửi ra hai chỗ: chân D10 sang ESP32, và cổng USB để xem bằng Serial Monitor (38400).
*/
#include <SoftwareSerial.h>

const int HX711_DATA = 2;
const int HX711_CLOCK = 3;
const int TRIG_PIN[3] = {5, 7, 9};
const int ECHO_PIN[3] = {4, 6, 8};
const long BAUD = 38400;
// D10 gửi sang IO16 của ESP32, qua cầu chia áp. D11 là chân nhận mà thư viện bắt buộc phải có, để trống.
// Không dùng D1 vì nó chung với cổng USB: nạp code là ESP32 nhận phải rác.
SoftwareSerial toEsp32(11, 10);

// HX711 gửi số đo 24 bit qua 2 dây: mỗi xung clock lấy ra 1 bit, bit cao trước.
// Xung clock cao quá 60 micro giây thì HX711 đi ngủ, nên không để bị ngắt trong lúc đó.
bool clockBit() {
  noInterrupts();
  digitalWrite(HX711_CLOCK, HIGH);
  bool bit = digitalRead(HX711_DATA);
  digitalWrite(HX711_CLOCK, LOW);
  interrupts();
  return bit;
}

long readHx711() {
  long value = 0;
  for (int i = 0; i < 24; i++) value = value * 2 + clockBit();
  clockBit();  // xung thứ 25: báo HX711 chuẩn bị lần đo kế tiếp
  if (value >= 0x800000) value -= 0x1000000;  // số âm dạng 24 bit
  return value;
}

unsigned int readEcho(int sensor) {
  digitalWrite(TRIG_PIN[sensor], HIGH);
  delayMicroseconds(10);
  digitalWrite(TRIG_PIN[sensor], LOW);
  return pulseIn(ECHO_PIN[sensor], HIGH, 30000);
}

void setup() {
  Serial.begin(BAUD);
  toEsp32.begin(BAUD);
  toEsp32.stopListening();  // chỉ gửi
  pinMode(HX711_DATA, INPUT_PULLUP);  // đứt dây thì chân này ở mức cao, tức là "chưa có số mới"
  pinMode(HX711_CLOCK, OUTPUT);
  for (int i = 0; i < 3; i++) {
    pinMode(TRIG_PIN[i], OUTPUT);
    pinMode(ECHO_PIN[i], INPUT);
  }
}

// Mỗi vòng đo một cảm biến mức, lần lượt, để sóng của cảm biến này không lọt vào cảm biến kia.
void loop() {
  static int sensor = 0;
  unsigned int echo = readEcho(sensor);
  while (digitalRead(HX711_DATA) == HIGH) {}

  char line[40];
  snprintf(line, sizeof(line) - 6, "%ld %d %u", readHx711(), sensor, echo);
  byte check = 0;
  for (const char *c = line; *c; c++) check ^= *c;
  snprintf(line + strlen(line), 6, "*%02X\n", check);
  Serial.print(line);
  toEsp32.print(line);
  sensor = (sensor + 1) % 3;
}
