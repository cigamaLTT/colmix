# Máy pha màu IoT – bản mô phỏng

Máy tự pha màu từ 3 lọ gouache CHINJOO: xanh trời (T), hồng cánh sen (H), vàng chanh (V). Chọn màu trên web, ESP32 bơm từng màu theo số gam cân được, khuấy, rồi lưu lịch sử. ESP32 chạy mô phỏng trên Wokwi nên không cần phần cứng.

| Dashboard | Mạch trên Wokwi |
|---|---|
| ![Dashboard](docs/dashboard.png) | ![Wokwi](docs/wokwi.png) |

## Kiến trúc

```
Dashboard ─HTTP/WebSocket─ Server Go ─MQTT─ Broker ─MQTT qua Wi-Fi─ ESP32 (Wokwi)
                              │                                       │ GPIO
                            SQLite                    LED (bơm, khuấy), HC-SR04, HX711, LCD, nút
```

| Tầng | Thư mục | Ngôn ngữ |
|---|---|---|
| Perception | `wokwi/` | C++ (Arduino, FreeRTOS) |
| Network | Wi-Fi, MQTT broker `broker.hivemq.com` | – |
| Middleware | `server/*.go` | Go, SQL (SQLite) |
| Application | `server/web/` | HTML, CSS, JavaScript |

## Đọc code theo thứ tự nào

1. `wokwi/sketch.ino`: đọc phần giới thiệu đầu file, rồi `runJob()` và `pumpColor()`. Đây là toàn bộ quy trình pha.
2. `server/main.go`: đầu file có danh sách các file còn lại làm gì.
3. `server/mqtt.go`: lệnh đi xuống và trạng thái đi lên như thế nào.
4. `server/web/app.js`: `connect()`, `render()` và `renderMachine()`.
5. `server/web/pha-mau.js`: số liệu ba màu và cách tính màu khi trộn (Kubelka-Munk).
6. `server/web/may-hinh.js`: dựng máy 3D.

## Chạy nhanh, không cần Wokwi

```bash
cd may-ao && ./chay.sh   # đăng nhập web: admin / admin
```

Lệnh này biên dịch đúng file `wokwi/sketch.ino` để chạy trên máy tính Linux, kèm một MQTT broker nội bộ và server, rồi mở http://localhost:8080. Không cần mạng. Phần cứng (cân, cảm biến, bơm, LCD) là giả lập trong `may-ao/phan-cung-gia`. Gõ `nghet 1`, `vang 19`, `wifi 0` vào terminal để thử các lỗi. Cần có `g++` và Go.

## Chạy

**1. Server** (cần [Go](https://go.dev/dl/)):

```
git clone https://github.com/cigamaLTT/may-pha-mau-iot.git
cd may-pha-mau-iot/simulation/server
go run .
```

Mở http://localhost:8080.

**2. ESP32 trên Wokwi**

1. Mở https://wokwi.com/projects/new/esp32
2. Dán `wokwi/sketch.ino` vào tab `sketch.ino`, `wokwi/diagram.json` vào tab `diagram.json`.
3. Bấm mũi tên cạnh tab `Library Manager`, chọn **Upload file(s)...**, chọn `wokwi/libraries.txt`.
4. Bấm nút chạy màu xanh. Serial hiện `MQTT OK` là đã kết nối, dashboard chuyển sang "Trực tuyến".
5. Đăng nhập Wokwi rồi bấm Save để có link nộp bài.

Phải giữ tab Wokwi hiển thị, vì trình duyệt làm chậm tab chạy ngầm.

## Kịch bản demo

1. Chọn **Cam**, cỡ **30** g, bấm **Pha 30 g Cam**: kiểm tra mức → trừ bì → bơm H 9 g → bơm V 21 g → khuấy → xong.
2. Dưới hình máy, bấm **Nhấc khay**, **Đổ màu đi**, **Đặt khay lại** (thay cho tay người): cân tự thấy khay trống và mở khóa nút Pha. Pha mẻ nữa rồi bấm **Dừng** (trên web hoặc nút đỏ): mọi động cơ tắt.
3. Bấm vào cảm biến ngăn vàng, kéo khoảng cách lên 19 cm: web báo "Không đủ vàng" và khóa nút Pha.
4. Trả cảm biến về 5 cm, gạt công tắc "nghẹt ống", đổ khay, pha lại: sau khoảng 3 giây báo lỗi và tắt bơm.
5. Đổ khay, rồi pha bằng nút trên mạch (Chọn màu, Bắt đầu): mẻ vẫn hiện trong lịch sử trên web.

## Topic MQTT

Tiền tố `phamau-k7q2x9/01`. Đổi thì sửa cả `TOPIC` trong `sketch.ino` và biến môi trường `TOPIC` của server.

| Topic | Hướng | QoS | Nội dung |
|---|---|---|---|
| `/cmd` | server → ESP32 | 1 | `{"commandId","action":"mix","label","t","h","v","totalGram"}` hoặc `{"action":"stop"}` hoặc `{"action":"tray","step":"lift"/"pour"/"place"}` (chỉ trong mô phỏng, thay tay người) hoặc `{"action":"ack","commandId"}` |
| `/telemetry` | ESP32 → server | 0 | trạng thái, số gam, mức màu, mỗi 0,5 giây khi pha, 5 giây khi rảnh, và ngay khi đổi trạng thái |
| `/result` | ESP32 → server | 0, gửi lại mỗi 3 giây đến khi có `ack` | kết quả khi mẻ kết thúc |
| `/status` | ESP32 / broker | retained, Last Will QoS 1 | `online` / `offline` |

## Khi mất mạng, mất điện

- Đang pha mà mất mạng: ESP32 pha tiếp đến xong rồi tự kết nối lại.
- Kết quả lưu trong flash (tối đa 20 mẻ) và gửi lại đến khi server xác nhận đã ghi database.
- Mất điện giữa mẻ: có điện lại thì máy không tự bơm tiếp, lịch sử ghi "Mất điện giữa mẻ".
- Lệnh gửi lúc ESP32 offline bị bỏ, để máy không tự bơm khi có mạng lại.

## Tiết kiệm điện khi rảnh

CPU 80 MHz thay vì 240, Wi-Fi modem sleep, đo và gửi thưa hơn, tắt đèn LCD sau 1 phút. Không dùng deep sleep vì máy phải luôn nhận được lệnh.

## API

`GET/POST /api/recipes`, `DELETE /api/recipes/{id}`, `GET /api/batches`, `POST /api/mix`, `POST /api/stop`, `GET /ws`

## Biến môi trường của server

`ADDR` (mặc định `localhost:8080`; dùng `:8080` để điện thoại cùng Wi-Fi mở được), `PASSWORD` (bật đăng nhập, tài khoản `admin`), `DB`, `TOPIC`, `MQTT_URL`, `MQTT_USER`, `MQTT_PASS`.

## Chân ESP32

| Thiết bị | GPIO |
|---|---|
| Bơm C / M / Y | 25 / 27 / 32 |
| Động cơ khuấy | 33 |
| HC-SR04 Trig C / M / Y | 16 / 17 / 18 |
| HC-SR04 Echo C / M / Y | 34 / 35 / 36 |
| Nút Chọn / Bắt đầu / Dừng | 13 / 14 / 4 |
| LCD SDA / SCL | 21 / 22 |
| HX711 DT / SCK | 19 / 23 |
| Công tắc giả lập nghẹt ống | 39 |

## Khác với máy thật (nên ghi trong báo cáo)

- LED thay cho DRV8833, bơm và động cơ khuấy.
- Cân = số đọc HX711 (kéo tay trên Wokwi) + lượng màu giả lập trong `simulatedPaint()`, vì cân của Wokwi không tự tăng khi bơm chạy. Máy thật bỏ phần giả lập và hiệu chuẩn lại `HX711_PER_GRAM`.
- Mức màu lấy từ cảm biến kéo tay nên không tự giảm khi bơm.
- Echo của HC-SR04 thật là 5 V, phải qua cầu phân áp xuống 3,3 V.
- Bản chạy trên máy (`may-ao`) có tài khoản MQTT và phân quyền topic. Bản Wokwi dùng broker công cộng không có mật khẩu, ai biết topic cũng gửi lệnh được. Máy thật nên dùng broker riêng có tài khoản và TLS; server đã hỗ trợ qua `MQTT_URL=ssl://...`, còn firmware cần đổi sang `WiFiClientSecure`.
