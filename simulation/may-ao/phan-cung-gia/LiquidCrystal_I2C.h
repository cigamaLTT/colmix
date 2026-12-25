#pragma once
#include "Arduino.h"
extern std::string screen[4];
struct LiquidCrystal_I2C {
  int r = 0;
  LiquidCrystal_I2C(int, int, int) {}
  void init() {}
  void backlight() {
    puts("LCD on");
    fflush(stdout);
  }
  void noBacklight() {
    puts("LCD off");
    fflush(stdout);
  }
  void setCursor(int, int y) { r = y; }
  void print(const char* s) { screen[r] = s; }
};
