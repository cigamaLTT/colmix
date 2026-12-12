#include <Arduino.h>
constexpr uint8_t LED_PIN = 2;
void flashOnce() {
  digitalWrite(LED_PIN, HIGH);
  delay(120);
  digitalWrite(LED_PIN, LOW);
  delay(120);
}
void setup() {
  Serial.begin(115200);
  pinMode(LED_PIN, OUTPUT);
  digitalWrite(LED_PIN, LOW);
  Serial.println("LED test: GPIO2, two quick flashes then a pause");
}
void loop() {
  flashOnce();
  flashOnce();
  delay(1000);
}
