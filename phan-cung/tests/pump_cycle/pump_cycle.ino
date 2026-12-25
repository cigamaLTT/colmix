#include <Arduino.h>

constexpr uint8_t IN1_PIN = 25;
constexpr uint8_t IN2_PIN = 26;

// LOW/LOW = coast stop; HIGH/LOW = forward; LOW/HIGH = reverse.
// The two-second stops separate every change of direction.
const uint32_t STEP_MS[] = {3000, 2000, 3000, 2000};
const char *const STEP_NAME[] = {"FORWARD", "STOP_AFTER_FORWARD", "REVERSE", "STOP_AFTER_REVERSE"};
uint8_t stepIndex = 0;
uint32_t stepStartedAt = 0;
uint32_t cycleNumber = 1;

void stopPump() {
  digitalWrite(IN1_PIN, LOW);
  digitalWrite(IN2_PIN, LOW);
}

void enterStep() {
  stopPump();
  if (stepIndex == 0) digitalWrite(IN1_PIN, HIGH);
  if (stepIndex == 2) digitalWrite(IN2_PIN, HIGH);
  stepStartedAt = millis();
  Serial.printf("t=%lu ms cycle=%lu state=%s IN1=%d IN2=%d duration=%lu ms\n",
                (unsigned long)stepStartedAt, (unsigned long)cycleNumber,
                STEP_NAME[stepIndex], digitalRead(IN1_PIN), digitalRead(IN2_PIN),
                (unsigned long)STEP_MS[stepIndex]);
}

void setup() {
  // Set the output latches LOW before enabling the GPIO output drivers.
  digitalWrite(IN1_PIN, LOW);
  digitalWrite(IN2_PIN, LOW);
  pinMode(IN1_PIN, OUTPUT);
  pinMode(IN2_PIN, OUTPUT);
  stopPump();
  Serial.begin(115200);
  delay(1000);
  Serial.println("PUMP_CYCLE_READY GPIO25=IN1 GPIO26=IN2 SERIAL=115200");
  Serial.println("Cycle: FORWARD 3s -> STOP 2s -> REVERSE 3s -> STOP 2s, repeat.");
  enterStep();
}

void loop() {
  if ((uint32_t)(millis() - stepStartedAt) >= STEP_MS[stepIndex]) {
    stepIndex = (stepIndex + 1) % 4;
    if (stepIndex == 0) ++cycleNumber;
    enterStep();
  }
  delay(1);
}
