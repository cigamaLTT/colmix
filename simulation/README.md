# COLMIX: firmware, server và web

Máy tự pha màu từ 3 lọ C, M, Y: xanh lơ, hồng, vàng. Chọn màu trên web, máy bơm từng màu theo số gam cân được, khuấy, rồi lưu lịch sử. Một server quản lý nhiều máy.

![Bảng điều khiển khi máy vừa pha xong 100 g màu chàm](../slides/ky-thuat/anh/web.jpg)

## Kiến trúc

```
                          ┌──────────── server Go ────────────┐
Trình duyệt ──HTTP, WebSocket── API ── SQLite                 │
                          │      └──── broker MQTT ───────────┼──TLS── ESP32 (nhiều máy)
                          └───────────────────────────────────┘          ├── bơm, khuấy (qua DRV8833)
                                                                         └── Arduino Nano (UART): cân, 3 cảm biến mức
```

| Tầng | Thư mục | Ngôn ngữ |
|---|---|---|
| Perception | `esp32/`: lái động cơ, mạng. `nano/`: đọc cảm biến | C++ (Arduino, FreeRTOS) |
| Network | Wi-Fi, MQTT qua TLS, broker nằm trong server | – |
| Middleware | `server/*.go` | Go, SQL (SQLite) |
| Application | `server/web/src/` | TypeScript, React |

Ba nguyên tắc:

- **ESP32 tự quyết định bật tắt bơm** theo số cân Nano gửi sang. Mất mạng, mất server thì vẫn pha nốt đúng số gam. Mất số cân thì tắt bơm ngay, không bơm mò.
- **Kết quả không mất, không trùng.** Ghi vào flash trước, gửi lại đến khi server báo đã lưu.
- **Web không nối thẳng MQTT.** Mọi lệnh đi qua server để kiểm tra quyền.

## Đọc code theo thứ tự nào

1. `esp32/sketch.ino`: phần giới thiệu đầu file, rồi `runJob()` và `pumpColor()`. Đây là toàn bộ quy trình pha. `nano/nano.ino` rất ngắn, đầu file ghi định dạng dòng số gửi sang ESP32.
2. `server/main.go`: đầu file có danh sách các file còn lại làm gì.
3. `server/fleet.go` và `server/broker.go`: lệnh đi xuống đúng máy, trạng thái đi lên, ai được nối vào.
4. `server/web/src/App.tsx`: đầu file có danh sách các trang. Trang chính là `ChiTietMay.tsx`.
5. `server/web/pha-mau.js`: số liệu ba màu và cách tính màu khi trộn (Kubelka-Munk).

## Chạy trên máy tính

```bash
docker compose up              # sửa code rồi thì thêm --build
```

Mở http://localhost:8080. Mật khẩu của `admin` hiện trên terminal ở lần chạy đầu. Dữ liệu nằm trong volume của Docker, `docker compose down -v` là làm lại từ đầu.

Lúc đầu chưa có máy nào. Đặt địa chỉ server trong `.env` và thêm máy theo [TRIEN-KHAI.md](TRIEN-KHAI.md).

## Test

```bash
cd server && go test -count=1 .     # vài giây
cd server/web && npm ci && npm test
make esp32-cai                      # một lần, khoảng 7 GB
make esp32 && make nano             # biên dịch cho ESP32 và Nano, không nạp
```

Phần này chạy ngoài Docker, cần Go, Node, `make` và `arduino-cli`.

Test tự động kiểm tra server (quyền, đăng nhập, broker, cảnh báo, sao lưu, nâng cấp database) và cách tính màu trên web. **Firmware không có test tự động**, chỉ được kiểm tra là biên dịch được. Sửa quy trình pha hay phần dừng khẩn cấp thì phải thử lại trên máy: pha một mẻ, bấm Dừng, nhấc khay, rút dây Nano giữa mẻ.

## Sửa giao diện

```bash
cd server/web && npm ci
npm run dev      # sửa là thấy ngay, dữ liệu lấy từ server đang chạy ở cổng 8080
npm run build    # tạo lại dist/, rồi commit cả dist/ vì server nhúng thư mục này
```

## Topic MQTT

Tiền tố `colmix/<mã máy>/`. Mỗi máy chỉ gửi được vào topic của mình và chỉ nghe được `cmd` của mình.

| Topic | Hướng | QoS | Nội dung |
|---|---|---|---|
| `cmd` | server → ESP32 | 1 | `mix` (tỉ lệ %, tổng gam), `stop`, `ack` (đã lưu mẻ), `calibrate` (một bước hiệu chuẩn), `motor` (quay thử một động cơ) |
| `reply` | ESP32 → server | 0 | Nhận hay từ chối lệnh, kèm lý do |
| `telemetry` | ESP32 → server | 0 | Trạng thái, số gam, mức màu. Mỗi 0,5 giây khi pha, 5 giây khi rảnh, và ngay khi đổi trạng thái |
| `result` | ESP32 → server | 0, gửi lại mỗi 3 giây đến khi có `ack` | Kết quả một mẻ |
| `config` | ESP32 → server | 0 | Phiên bản firmware, hệ số hiệu chuẩn |
| `log` | ESP32 → server | 0 | Nhật ký |
| `status` | ESP32, hoặc broker khi máy mất kết nối | retained, Last Will QoS 1 | `online` / `offline` |

## Khi mất mạng, mất điện

- Đang pha mà mất mạng: ESP32 pha tiếp đến xong rồi tự nối lại.
- Kết quả lưu trong flash, tối đa 40 mẻ. Đầy thì máy không nhận mẻ mới, để không mất mẻ cũ.
- Mất điện giữa mẻ: có điện lại thì máy không tự bơm tiếp, lịch sử ghi "Mất điện giữa mẻ".
- Lệnh gửi lúc máy ngoại tuyến bị từ chối ngay, để máy không tự bơm khi có mạng lại. Máy không có nút, nên mất mạng thì không bắt đầu được mẻ mới.

## Tiết kiệm điện khi rảnh

CPU 80 MHz thay vì 240, Wi-Fi modem sleep, gửi thưa hơn, cho mạch lái động cơ ngủ. Chưa đo dòng điện. Không dùng deep sleep vì máy phải luôn nhận được lệnh.

## Nối dây

Sơ đồ đầy đủ, nguồn và các điểm phải đo trước khi cắm: [phan-cung/mach/](../phan-cung/mach/).

| Nano | Nối tới | | ESP32 | Nối tới |
|---|---|---|---|---|
| D2 / D3 | HX711 DT / SCK | | IO16 | Nano D10, qua cầu chia áp 1k/2k |
| D4 / D5 | Siêu âm C, Echo / Trig | | IO25 / 32 / 33 | bơm C / M / Y, qua DRV8833 |
| D6 / D7 | Siêu âm M, Echo / Trig | | IO27 | motor khuấy, qua DRV8833 |
| D8 / D9 | Siêu âm Y, Echo / Trig | | IO26 | EEP của hai DRV8833, cho driver thức hay ngủ |
| D10 | ESP32 IO16 | | IO13 | ULT của hai DRV8833, báo quá tải |

## Cần nhớ

- Phải hiệu chuẩn xong ba bước đầu trên web thì máy mới cho bơm.
- Quá 0,5 giây không có số cân thì máy tắt bơm.
- Máy không có nút dừng. Cần dừng ngay mà không có mạng thì cắt điện adapter.
