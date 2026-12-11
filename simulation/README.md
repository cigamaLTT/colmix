# COLMIX: firmware, server và web

Máy tự pha màu từ 3 lọ C, M, Y: xanh lơ, hồng, vàng. Chọn màu trên web, ESP32 bơm từng màu theo số gam cân được, khuấy, rồi lưu lịch sử. Một server quản lý nhiều máy.

| Web | Mạch trên Wokwi |
|---|---|
| ![Dashboard](docs/dashboard.png) | ![Wokwi](docs/wokwi.png) |

## Kiến trúc

```
                          ┌──────────── server Go ────────────┐
Trình duyệt ──HTTP, WebSocket── API ── SQLite                 │
                          │      └──── broker MQTT ───────────┼──TLS── ESP32 (nhiều máy)
                          └───────────────────────────────────┘          │ GPIO
                                                     bơm, khuấy, HC-SR04, HX711, LCD, nút
```

| Tầng | Thư mục | Ngôn ngữ |
|---|---|---|
| Perception | `wokwi/` | C++ (Arduino, FreeRTOS) |
| Network | Wi-Fi, MQTT qua TLS, broker nằm trong server | – |
| Middleware | `server/*.go` | Go, SQL (SQLite) |
| Application | `server/web/src/` | TypeScript, React |

Ba nguyên tắc:

- **ESP32 tự quyết định bật tắt bơm.** Mất mạng, mất server thì vẫn pha đúng và tự dừng khi có lỗi.
- **Kết quả không mất, không trùng.** Ghi vào flash trước, gửi lại đến khi server báo đã lưu.
- **Web không nối thẳng MQTT.** Mọi lệnh đi qua server để kiểm tra quyền.

## Đọc code theo thứ tự nào

1. `wokwi/sketch.ino`: phần giới thiệu đầu file, rồi `runJob()` và `pumpColor()`. Đây là toàn bộ quy trình pha.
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
| `may-1`, `may-2`, `may-3` | ESP32 ảo: đúng file `wokwi/sketch.ino`, biên dịch để chạy trên Linux |

Mở http://localhost:8080. Mật khẩu của `admin` hiện trên terminal ở lần chạy đầu. Dữ liệu nằm trong volume của Docker, `docker compose down -v` là làm lại từ đầu.

**Tạo sự cố** từ terminal khác, danh sách lệnh ở `may-ao/main.cpp`:

```bash
docker compose exec may-1 may-ao nghet 1     # máy 1 bị nghẹt ống, nghet 0 là hết
docker compose exec may-2 may-ao vang 19     # máy 2 gần hết vàng
docker compose exec may-3 may-ao wifi 0      # máy 3 mất mạng
docker compose exec may-1 may-ao nut 14      # bấm nút Bắt đầu trên máy 1
docker compose logs -f may-1                 # nhật ký và màn hình LCD của máy 1
```

**Thử thêm một máy mới như ngoài đời:** chạy `docker compose up may-4` ở terminal khác, trên web bấm **Thêm máy** và chép mã, rồi mở http://localhost:8104 (thay cho trang `192.168.4.1` của máy thật) và dán vào.

## Kịch bản demo

1. Mở máy 1, chọn **Cam**, cỡ **30** g, bấm **Pha 30 g Cam**: kiểm tra mức → trừ bì → bơm hồng 9 g → bơm vàng 21 g → khuấy → xong. Cùng lúc pha ở máy 2.
2. Dưới hình máy, bấm **Nhấc khay**, **Đổ màu đi**, **Đặt khay lại** (thay cho tay người). Pha mẻ nữa rồi bấm **Dừng**: mọi động cơ tắt.
3. Cho máy 1 nghẹt ống (`docker compose exec may-1 may-ao nghet 1`) rồi pha: sau khoảng 3 giây báo lỗi, tắt bơm, và có cảnh báo trên menu. Xong thì `nghet 0`.
4. Máy 2: `wifi 0`, rồi `nut 14` để pha bằng nút khi mất mạng. Cho `wifi 1`: mẻ đó tự lên lịch sử.
5. Thêm một người pha, chỉ giao máy 1. Đăng nhập bằng cửa sổ ẩn danh: chỉ thấy máy 1.

## Test

```bash
cd server && go test -count=1 .     # khoảng 3 phút, có chạy firmware trên máy ảo. Thêm -short để bỏ máy ảo
cd server/web && npm ci && npm test
make esp32-cai                      # một lần, khoảng 7 GB
make esp32                          # biên dịch cho ESP32 thật, không nạp
```

Phần này chạy ngoài Docker, cần Go, `g++`, `make`, `libssl-dev`, Node và `arduino-cli`.

`-count=1` là bắt buộc: Go không biết file `.ino` đã đổi nên có thể lấy kết quả cũ.

Các tình huống lỗi có test bằng máy ảo: mất mạng, mạng treo, mất điện giữa mẻ, nghẹt ống, nhấc khay, thiếu màu, đứt dây cảm biến, cân lệch, bơm mạnh khác thường, đầy bộ nhớ, lệnh trùng, mất xác nhận, server giả.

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
- Lệnh gửi lúc máy ngoại tuyến bị từ chối ngay, để máy không tự bơm khi có mạng lại.

## Tiết kiệm điện khi rảnh

CPU 80 MHz thay vì 240, Wi-Fi modem sleep, đo và gửi thưa hơn, tắt đèn LCD sau 1 phút. Chưa đo dòng điện. Không dùng deep sleep vì máy phải luôn nhận được lệnh.

## Chạy trên Wokwi

Bản mới **chưa thử lại trên Wokwi**. ESP32 trên Wokwi nằm ngoài Internet, nên chỉ nối được khi cổng MQTT của server mở ra Internet (xem [TRIEN-KHAI.md](TRIEN-KHAI.md)). Không nối thì vẫn pha được bằng nút.

1. Mở https://wokwi.com/projects/new/esp32, dán `sketch.ino` và `diagram.json`, thêm file `kieu.h`.
2. Mũi tên cạnh tab `Library Manager` → **Upload file(s)...** → `libraries.txt`.
3. Chạy, rồi dán mã cài đặt lấy từ web vào Serial Monitor và Enter.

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

## Khác với máy thật

- Bản mô phỏng biên dịch với `MO_PHONG=1`: cân là số đọc HX711 cộng lượng màu giả lập trong `simulatedTray()`. Bản cho máy thật (`MO_PHONG=0`) bỏ hẳn phần này.
- Máy thật phải hiệu chuẩn xong ba bước đầu trên web mới cho bơm.
- LED trên Wokwi thay cho DRV8833, bơm và động cơ khuấy.
- Echo của HC-SR04 thật là 5 V, phải qua cầu phân áp xuống 3,3 V.
- Nút Dừng do phần mềm đọc. Máy thật nên có thêm nút cắt thẳng nguồn động cơ.
