# make may-ao      biên dịch ESP32 ảo (sketch.ino chạy trên Linux), cần g++ và libssl-dev
# make esp32-cai   cài bộ biên dịch cho ESP32 và Nano vào .arduino/ (khoảng 7 GB, chỉ cần một lần)
# make esp32       biên dịch firmware cho ESP32 thật, không nạp vào board
# make nano        biên dịch firmware cho Arduino Nano, không nạp vào board
# make thu-mach    biên dịch bài thử lúc vừa ráp mạch, không nạp vào board

may-ao: may-ao/build/may-ao
.PHONY: may-ao esp32 nano thu-mach esp32-cai

may-ao/build/may-ao: may-ao/main.cpp $(wildcard may-ao/phan-cung-gia/* esp32/*.ino esp32/*.h) Makefile
	mkdir -p may-ao/build
	g++ -std=c++20 -O1 -w -pthread -DESP32 -DARDUINO=10819 -DMO_PHONG=1 \
	  -DARDUINOJSON_ENABLE_ARDUINO_STRING=0 -DARDUINOJSON_ENABLE_ARDUINO_STREAM=0 \
	  -DARDUINOJSON_ENABLE_ARDUINO_PRINT=0 -DARDUINOJSON_ENABLE_PROGMEM=0 \
	  -Imay-ao -Imay-ao/phan-cung-gia -Imay-ao/thu-vien/PubSubClient -Imay-ao/thu-vien/ArduinoJson \
	  may-ao/main.cpp may-ao/thu-vien/PubSubClient/PubSubClient.cpp -lssl -lcrypto -o $@

KHO := $(CURDIR)/.arduino
CLI := arduino-cli --config-file $(KHO)/arduino-cli.yaml

define CAU_HINH
board_manager:
  additional_urls: [https://espressif.github.io/arduino-esp32/package_esp32_index.json]
directories: { data: $(KHO)/data, downloads: $(KHO)/downloads, user: $(KHO)/user }
network: { connection_timeout: 1800s }
endef
export CAU_HINH

$(KHO)/arduino-cli.yaml: Makefile
	mkdir -p $(KHO)
	echo "$$CAU_HINH" > $@

esp32-cai: $(KHO)/arduino-cli.yaml
	$(CLI) core update-index
	$(CLI) core install esp32:esp32@4.0.0 arduino:avr@1.8.8
	$(CLI) lib install ArduinoJson@7.4.3 PubSubClient@2.8.0
	rm -rf $(KHO)/downloads

# Arduino bắt thư mục phải trùng tên với file .ino, còn thư mục của ta tên là esp32
esp32: $(KHO)/arduino-cli.yaml
	rm -rf $(KHO)/sketch && mkdir $(KHO)/sketch && cp esp32/*.ino esp32/*.h $(KHO)/sketch/
	$(CLI) compile --fqbn esp32:esp32:esp32 --warnings default \
	  --build-path $(KHO)/build $(KHO)/sketch

nano: $(KHO)/arduino-cli.yaml
	$(CLI) compile --fqbn arduino:avr:nano --warnings default --build-path $(KHO)/build-nano nano

# Bài thử lúc vừa ráp mạch, xem phan-cung/tests/thu_mach/README.md
thu-mach: $(KHO)/arduino-cli.yaml
	$(CLI) compile --fqbn esp32:esp32:esp32 --warnings default --build-path $(KHO)/build-thu-mach ../phan-cung/tests/thu_mach
