#pragma once
#include "Arduino.h"
struct IPAddress {
  uint8_t a[4] = {0};
  IPAddress() {}
  IPAddress(uint8_t x, uint8_t y, uint8_t z, uint8_t w) : a{x, y, z, w} {}
  uint8_t& operator[](int i) { return a[i]; }
};
