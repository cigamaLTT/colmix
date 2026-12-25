#!/usr/bin/env bash
# Biên dịch máy ảo và server vào build/
set -e
cd "$(dirname "$0")"
mkdir -p build
g++ -std=c++20 -O1 -w -pthread -DESP32 -DARDUINO=10819 \
  -DARDUINOJSON_ENABLE_ARDUINO_STRING=0 -DARDUINOJSON_ENABLE_ARDUINO_STREAM=0 \
  -DARDUINOJSON_ENABLE_ARDUINO_PRINT=0 -DARDUINOJSON_ENABLE_PROGMEM=0 \
  -I. -Iphan-cung-gia -Ithu-vien/PubSubClient -Ithu-vien/ArduinoJson \
  main.cpp thu-vien/PubSubClient/PubSubClient.cpp -lssl -lcrypto -o build/may-ao
(cd ../server && go build -o ../may-ao/build/colmix .)
