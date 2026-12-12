#include <Arduino.h>
#include <WiFi.h>
void setup() {
  Serial.begin(115200);
  delay(1000);
  Serial.printf("Chip: %s rev %u, cores: %u\n", ESP.getChipModel(), ESP.getChipRevision(), ESP.getChipCores());
  Serial.printf("CPU: %u MHz, flash: %u bytes, heap: %u bytes, PSRAM: %u bytes\n", ESP.getCpuFreqMHz(), ESP.getFlashChipSize(), ESP.getFreeHeap(), ESP.getPsramSize());
  WiFi.mode(WIFI_STA);
  Serial.printf("Station MAC: %s\n", WiFi.macAddress().c_str());
  int count = WiFi.scanNetworks();
  Serial.printf("Wi-Fi scan result: %d networks (negative means error)\n", count);
  WiFi.scanDelete();
}
void loop() {
  Serial.printf("Uptime: %lu ms, free heap: %u\n", millis(), ESP.getFreeHeap());
  delay(5000);
}
