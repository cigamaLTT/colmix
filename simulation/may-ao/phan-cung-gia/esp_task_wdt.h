#pragma once
// Watchdog giả: không làm gì. Máy ảo treo thì test hết giờ chờ và báo.
#include <cstdint>
#define ESP_OK 0
struct esp_task_wdt_config_t {
  uint32_t timeout_ms, idle_core_mask;
  bool trigger_panic;
};
inline int esp_task_wdt_reconfigure(const esp_task_wdt_config_t*) { return ESP_OK; }
inline int esp_task_wdt_init(const esp_task_wdt_config_t*) { return ESP_OK; }
inline int esp_task_wdt_add(void*) { return ESP_OK; }
inline int esp_task_wdt_reset() { return ESP_OK; }
