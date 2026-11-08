#!/usr/bin/env bash
# Chạy cả hệ thống trên một máy, không cần Wokwi và không cần mạng:
#   ESP32 ảo  ->  MQTT broker nội bộ  ->  server Go  ->  http://localhost:8080
set -e
cd "$(dirname "$0")"
mkdir -p build

# Mật khẩu MQTT sinh mới mỗi lần chạy, không nằm trong mã nguồn
export TOPIC=phamau-k7q2x9/01
export ESP32_PASS=$(openssl rand -hex 16) SERVER_PASS=$(openssl rand -hex 16)
# Đăng nhập web: admin / admin. Đổi mật khẩu: PASSWORD=abc ./chay.sh
export PASSWORD=${PASSWORD-admin}

# Cùng một sketch, chỉ đổi địa chỉ broker về máy này và điền tài khoản
sed -e 's/"broker.hivemq.com"/"127.0.0.1"/' -e 's/MQTT_PORT = 1883;/MQTT_PORT = 18883;/' \
  -e 's/MQTT_USER = nullptr/MQTT_USER = "esp32"/' -e "s/MQTT_PASS = nullptr/MQTT_PASS = \"$ESP32_PASS\"/" ../wokwi/sketch.ino > build/sketch.ino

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
(cd ../server && MQTT_URL=tcp://127.0.0.1:18883 MQTT_USER=server MQTT_PASS=$SERVER_PASS exec ../may-ao/build/server) > build/server.log 2>&1 &
sleep 0.5
echo "Mở http://localhost:8080${PASSWORD:+ , đăng nhập admin / $PASSWORD}"
NVS=build/flash build/esp32
