#!/usr/bin/env bash
# Chạy cả hệ thống trên một máy, không cần Wokwi và không cần mạng:
#   ESP32 ảo  ->  MQTT broker nội bộ  ->  server Go  ->  http://localhost:8080
set -e
cd "$(dirname "$0")"
mkdir -p build

# Cùng một sketch, chỉ đổi địa chỉ broker về máy này
sed -e 's/"broker.hivemq.com"/"127.0.0.1"/' -e 's/MQTT_PORT = 1883;/MQTT_PORT = 18883;/' ../wokwi/sketch.ino > build/sketch.ino

echo "Đang biên dịch..."
g++ -std=c++20 -O1 -w -pthread -DESP32 -DARDUINO=10819 \
  -DARDUINOJSON_ENABLE_ARDUINO_STRING=0 -DARDUINOJSON_ENABLE_ARDUINO_STREAM=0 \
  -DARDUINOJSON_ENABLE_ARDUINO_PRINT=0 -DARDUINOJSON_ENABLE_PROGMEM=0 \
  -I. -Iphan-cung-gia -Ithu-vien/PubSubClient -Ithu-vien/ArduinoJson \
  main.cpp thu-vien/PubSubClient/PubSubClient.cpp -o build/esp32
(cd broker && go build -o ../build/broker .)
(cd ../server && go build -o ../may-ao/build/server .)

trap 'kill $(jobs -p) 2>/dev/null' EXIT
build/broker > build/broker.log 2>&1 &
sleep 0.5
(cd ../server && MQTT_URL=tcp://127.0.0.1:18883 exec ../may-ao/build/server) > build/server.log 2>&1 &
sleep 0.5
echo "Mở http://localhost:8080"
NVS=build/flash build/esp32
