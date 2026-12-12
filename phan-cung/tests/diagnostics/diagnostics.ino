#include <Arduino.h>
#if defined(TEST_BLE_ONLY)
#include <BLE.h>
#elif defined(TEST_CLASSIC_ONLY)
#include <BluetoothSerial.h>
#else
#include <WiFi.h>
#endif
#include <esp_mac.h>
#include <esp_heap_caps.h>

static volatile uint32_t coreResult[2] = {0, 0};
void coreCheck(void *arg) {
  int slot = (int)(intptr_t)arg;
  uint32_t value = 0x12345678;
  for (uint32_t i=0; i<100000; ++i) value = (value * 1664525U) + 1013904223U;
  coreResult[slot] = value;
  vTaskDelete(nullptr);
}
void setup() {
  Serial.begin(115200); delay(1500);
  Serial.println("DIAGNOSTICS_BEGIN");
  Serial.printf("CHIP model=%s rev=%u cores=%u cpu_mhz=%u flash_bytes=%u psram_bytes=%u\n",ESP.getChipModel(),ESP.getChipRevision(),ESP.getChipCores(),ESP.getCpuFreqMHz(),ESP.getFlashChipSize(),ESP.getPsramSize());
  uint8_t mac[6] = {}; esp_err_t err = esp_efuse_mac_get_default(mac);
  Serial.printf("FACTORY_MAC err=%d value=%02x:%02x:%02x:%02x:%02x:%02x\n",err,mac[0],mac[1],mac[2],mac[3],mac[4],mac[5]);
  bool nonzero=false; for (auto c: mac) nonzero |= c!=0;
  if (!nonzero || err!=ESP_OK) {
    const uint8_t temporary[6]={0x02,0x45,0x53,0x50,0x32,0x10};
    Serial.printf("TEMPORARY_BASE_MAC err=%d (RAM only; factory identity remains unverified)\n",esp_base_mac_addr_set(temporary));
  }
  const size_t size=65536;
  uint8_t *buffer=(uint8_t*)heap_caps_malloc(size,MALLOC_CAP_INTERNAL|MALLOC_CAP_8BIT);
  bool ok=buffer!=nullptr;
  if (buffer) {
    for (unsigned pass=0; pass<3; ++pass) {
      for(size_t i=0;i<size;++i) buffer[i]=(uint8_t)((i*37+pass*85)^(i>>8));
      for(size_t i=0;i<size;++i) if(buffer[i]!=(uint8_t)((i*37+pass*85)^(i>>8))) ok=false;
    }
    heap_caps_free(buffer);
  }
  Serial.printf("RAM_64K %s heap_integrity=%d free_heap=%u\n",ok?"PASS":"FAIL",heap_caps_check_integrity_all(true),ESP.getFreeHeap());
  BaseType_t c0=xTaskCreatePinnedToCore(coreCheck,"core0test",2048,(void*)0,1,nullptr,0);
  BaseType_t c1=xTaskCreatePinnedToCore(coreCheck,"core1test",2048,(void*)1,1,nullptr,1);
  unsigned long deadline=millis()+5000;
  while ((!coreResult[0] || !coreResult[1]) && (long)(deadline-millis())>0) delay(10);
  Serial.printf("DUAL_CORE task0=%d task1=%d result0=%08lx result1=%08lx match=%d\n",c0,c1,(unsigned long)coreResult[0],(unsigned long)coreResult[1],coreResult[0]!=0 && coreResult[0]==coreResult[1]);
#if !defined(TEST_BLE_ONLY) && !defined(TEST_CLASSIC_ONLY)
  Serial.printf("WIFI_INIT ok=%d\n",WiFi.mode(WIFI_STA));
  int count=WiFi.scanNetworks(false,true);
  Serial.printf("WIFI_SCAN count=%d (0 can mean no nearby networks)\n",count);
  WiFi.scanDelete(); WiFi.mode(WIFI_OFF);
  bool ap=WiFi.softAP("ESP32-Diagnostic-Test", "esp32test2026", 1, true, 1);
  Serial.printf("WIFI_SOFTAP_INIT ok=%d (peer link not tested)\n",ap);
  delay(500); WiFi.softAPdisconnect(true); WiFi.mode(WIFI_OFF);
#elif defined(TEST_BLE_ONLY)
  BTStatus status=BLE.begin("ESP32-Diagnostics");
  Serial.printf("BLE_INIT ok=%d status=%s\n",(bool)status,status.toString());
  if (status) {
    BLEScan scan=BLE.getScan();
    if(scan) {
      scan.setActiveScan(false);
      auto results=scan.startBlocking(5000);
      Serial.printf("BLE_SCAN count=%u (0 can mean no nearby advertisers)\n",(unsigned)results.size());
    }
  }
#else
  BluetoothSerial bt;
  auto started=bt.begin("ESP32-Diagnostic-Classic");
  Serial.printf("BT_CLASSIC_SPP_INIT ok=%d (peer link not tested)\n",(bool)started);
  delay(1000); bt.end();
#endif
  Serial.println("EXTERNAL_IO NOT_TESTED: requires board pinout and loopback/measurement hardware");
  Serial.println("DIAGNOSTICS_END");
}
void loop() {
  Serial.printf("HEARTBEAT uptime_ms=%lu free_heap=%u\n",millis(),ESP.getFreeHeap());
  delay(5000);
}
