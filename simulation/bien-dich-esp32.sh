#!/usr/bin/env bash
# Biên dịch firmware cho ESP32 thật (chỉ biên dịch, không nạp vào board).
#   ./bien-dich-esp32.sh cai   cài bộ biên dịch vào .arduino/ (khoảng 7 GB, chỉ cần một lần)
#   ./bien-dich-esp32.sh       biên dịch
set -euo pipefail
cd "$(dirname "$0")"
kho=$PWD/.arduino
mkdir -p "$kho"
cat > "$kho/arduino-cli.yaml" <<E2
board_manager:
  additional_urls: [https://espressif.github.io/arduino-esp32/package_esp32_index.json]
directories: { data: $kho/data, downloads: $kho/downloads, user: $kho/user }
network: { connection_timeout: 1800s }
E2
cli() { arduino-cli --config-file "$kho/arduino-cli.yaml" "$@"; }

if [ "${1:-}" = cai ]; then
  cli core update-index
  cli core install esp32:esp32@4.0.0
  cli lib install ArduinoJson@7.4.3 PubSubClient@2.8.0 "LiquidCrystal I2C"
  rm -rf "$kho/downloads"
  exit
fi
# Arduino bắt thư mục phải trùng tên với file .ino, còn thư mục của ta tên là wokwi
rm -rf "$kho/sketch" && mkdir "$kho/sketch" && cp wokwi/*.ino wokwi/*.h "$kho/sketch/"
cli compile --fqbn esp32:esp32:esp32 --warnings default \
  --build-property compiler.cpp.extra_flags=-DMO_PHONG=0 --build-path "$kho/build" "$kho/sketch"
