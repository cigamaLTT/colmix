# COLMIX: firmware, server và web

Máy tự pha màu từ 3 lọ C, M, Y: xanh lơ, hồng, vàng. Chọn màu trên web, máy bơm từng màu theo số gam cân được, khuấy, rồi lưu lịch sử. Một server quản lý nhiều máy.

![Dashboard](docs/dashboard.png)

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

| Container | Chạy gì |
|---|---|
| `server` | Server Go, trong đó có broker MQTT, database và giao diện web |
| `may-1`, `may-2`, `may-3` | Máy ảo: đúng file `esp32/sketch.ino`, biên dịch để chạy trên Linux. Nano, cân, bơm là giả lập |

Mở http://localhost:8080. Mật khẩu của `admin` hiện trên terminal ở lần chạy đầu. Dữ liệu nằm trong volume của Docker, `docker compose down -v` là làm lại từ đầu.

**Tạo sự cố** từ terminal khác, danh sách lệnh ở `may-ao/main.cpp`:

```bash
docker compose exec may-1 may-ao nghet 1     # máy 1 bị nghẹt ống, nghet 0 là hết
docker compose exec may-2 may-ao vang 19     # máy 2 gần hết vàng
docker compose exec may-3 may-ao wifi 0      # máy 3 mất mạng
docker compose exec may-1 may-ao nano 0      # máy 1 tuột dây từ Nano sang ESP32
docker compose logs -f may-1                 # nhật ký của máy 1
```

**Thử thêm một máy mới như ngoài đời:** chạy `docker compose up may-4` ở terminal khác, trên web bấm **Thêm máy** và chép mã, rồi mở http://localhost:8104 (thay cho trang `192.168.4.1` của máy thật) và dán vào.

## Kịch bản demo

1. Mở máy 1, chọn **Cam**, cỡ **30** g, bấm **Pha 30 g Cam**: kiểm tra mức → trừ bì → bơm hồng 9 g → bơm vàng 21 g → khuấy → xong. Cùng lúc pha ở máy 2.
2. Dưới hình máy, bấm **Nhấc khay**, **Đổ màu đi**, **Đặt khay lại** (thay cho tay người). Pha mẻ nữa rồi bấm **Dừng**: mọi động cơ tắt.
3. Cho máy 1 nghẹt ống (`docker compose exec may-1 may-ao nghet 1`) rồi pha: sau khoảng 3 giây báo lỗi, tắt bơm, và có cảnh báo trên menu. Xong thì `nghet 0`.
4. Máy 2: đang pha thì `wifi 0`. Máy pha nốt mẻ dù web báo ngoại tuyến. Cho `wifi 1`: mẻ đó tự lên lịch sử.
5. Máy 3: đang pha thì `nano 0`. Bơm tắt, web báo mất số cân. Xong thì `nano 1`.
6. Thêm một người pha, chỉ giao máy 1. Đăng nhập bằng cửa sổ ẩn danh: chỉ thấy máy 1.

## Test

```bash
cd server && go test -count=1 .     # khoảng 3 phút, có chạy firmware trên máy ảo. Thêm -short để bỏ máy ảo
cd server/web && npm ci && npm test
make esp32-cai                      # một lần, khoảng 7 GB
make esp32 && make nano             # biên dịch cho ESP32 và Nano thật, không nạp
```

Phần này chạy ngoài Docker, cần Go, `g++`, `make`, `libssl-dev`, Node và `arduino-cli`.

`-count=1` là bắt buộc: Go không biết file `.ino` đã đổi nên có thể lấy kết quả cũ.

Các tình huống lỗi có test bằng máy ảo: mất mạng, mạng treo, mất điện giữa mẻ, nghẹt ống, nhấc khay, thiếu màu, đứt dây cảm biến, tuột dây và nhiễu dây từ Nano, driver quá tải, cân lệch, bơm mạnh khác thường, đầy bộ nhớ, lệnh trùng, mất xác nhận, server giả.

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
| `cmd` | server → ESP32 | 1 | `mix` (tỉ lệ %, tổng gam), `stop`, `ack` (đã lưu mẻ), `calibrate` (một bước hiệu chuẩn), `tray` (chỉ trong mô phỏng, thay tay người) |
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

Sơ đồ đầy đủ, nguồn và các điểm phải đo trước khi cắm: [phan-cung/mach/](../phan-cung/mach/). Mạch chưa lắp.

| Nano | Nối tới | | ESP32 | Nối tới |
|---|---|---|---|---|
| D2 / D3 | HX711 DT / SCK | | IO16 | Nano D10, qua cầu chia áp 1k/2k |
| D4 / D5 | Siêu âm C, Echo / Trig | | IO25 / 32 / 33 | bơm C / M / Y, qua DRV8833 |
| D6 / D7 | Siêu âm M, Echo / Trig | | IO27 | motor khuấy, qua DRV8833 |
| D8 / D9 | Siêu âm Y, Echo / Trig | | IO26 | EEP của hai DRV8833, cho driver thức hay ngủ |
| D10 | ESP32 IO16 | | IO13 | ULT của hai DRV8833, báo quá tải |

## Khác với máy thật

- Bản máy ảo biên dịch với `MO_PHONG=1`. Nano giả trong `may-ao/main.cpp` gửi số đúng định dạng của `nano/nano.ino`, tính từ lượng màu mà bơm giả lập đã chảy ra.
- Máy thật phải hiệu chuẩn xong ba bước đầu trên web mới cho bơm.
- Máy thật tắt bơm khi mất số cân quá 0,5 giây. Máy ảo để 1,5 giây, vì khi test nó chạy nhanh gấp 5.
- Bơm giả lập chảy tới 10 g/giây. Bơm nhu động nhỏ ngoài đời thường chậm hơn nhiều lần, nên phải đo rồi chỉnh lại `SLOW_SPEED` và `NO_FLOW_MS`.
- Máy không có nút dừng. Cần dừng ngay mà không có mạng thì cắt điện adapter.
