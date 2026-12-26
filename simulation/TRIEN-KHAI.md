# Triển khai COLMIX

Dành cho người đặt server và lắp máy. Cần một máy Linux luôn bật có Docker, cùng mạng với các máy pha màu. Không cần Internet sau khi đã tạo image.

Phần server dưới đây đã chạy thử trên một máy tính với máy ảo. Phần lắp ESP32 thật **chưa thử trên board**.

## 1. Đặt server

Ở thư mục gốc của dự án, tạo file `.env`, thay `192.168.1.10` bằng địa chỉ của máy đặt server. Nên đặt địa chỉ này cố định trên router, vì các máy pha màu ghi nhớ nó.

```
MQTT_HOST=192.168.1.10
MQTT_NGHE=0.0.0.0:8883
MAY_AO=0
TRUST_PROXY=1
RESTART=unless-stopped
```

```bash
docker compose up -d --build server            # chỉ server, không có máy ảo
docker compose logs server | grep 'admin /'    # mật khẩu lần đầu, đăng nhập xong phải đổi
```

Server lỗi hay máy tính khởi động lại thì Docker tự chạy lại server. Dừng hẳn: `docker compose stop server`. Lúc server tắt, các máy vẫn pha nốt mẻ đang làm và gửi kết quả khi nối lại được.

## 2. Mở web cho các máy khác

Đừng mở thẳng cổng 8080 ra mạng: mật khẩu sẽ đi không mã hóa. Đặt [Caddy](https://caddyserver.com) phía trước để có HTTPS. `/etc/caddy/Caddyfile`:

```
colmix.example.com {            # có tên miền: Caddy tự xin chứng chỉ
    reverse_proxy localhost:8080
}
```

Chỉ dùng trong mạng nội bộ, không có tên miền:

```
https://192.168.1.10 {
    tls internal                 # trình duyệt sẽ cảnh báo đến khi cài chứng chỉ gốc của Caddy
    reverse_proxy localhost:8080
}
```

`TRUST_PROXY=1` chỉ đặt khi có Caddy phía trước. Không có Caddy mà đặt thì kẻ dò mật khẩu giả được địa chỉ IP.

Tường lửa chỉ cần mở 443 (web) và 8883 (máy pha màu).

## 3. Thêm một máy

1. Biên dịch và nạp firmware cho hai board. Mọi máy dùng chung một bản. Trước khi cắm USB vào board nào thì rút dây 5 V của board đó:
   ```bash
   cd simulation
   make esp32-cai     # một lần, khoảng 7 GB
   make esp32 nano
   arduino-cli --config-file .arduino/arduino-cli.yaml upload --fqbn arduino:avr:nano \
     --input-dir .arduino/build-nano -p /dev/ttyUSB0      # Nano. Không nạp được thì thử arduino:avr:nano:cpu=atmega328old
   arduino-cli --config-file .arduino/arduino-cli.yaml upload --fqbn esp32:esp32:esp32 \
     --input-dir .arduino/build -p /dev/ttyUSB0           # ESP32
   ```
   Nạp xong Nano, mở Serial Monitor ở 38400: mỗi giây khoảng 10 dòng số, đặt vật lên cân thì số đầu dòng đổi.
   Nạp xong ESP32, mở Serial Monitor ở 115200: chép dòng `Ghi lên nhãn: Wi-Fi COLMIX-…, mật khẩu …` lên nhãn dán ở máy. Hai thứ này cố định, chỉ đổi khi xóa flash.
2. Trên web bấm **Thêm máy**, chép mã cài đặt. Mã chỉ hiện một lần.
3. Cắm điện cho máy. Dùng điện thoại vào Wi-Fi ghi trên nhãn, mở http://192.168.4.1, chọn Wi-Fi của nơi đặt máy (loại 2,4 GHz), nhập mật khẩu và dán mã. Bấm Lưu thì máy thử nối ngay, sai thì báo để nhập lại. Lúc đó điện thoại có thể rớt khỏi Wi-Fi của máy vài giây, cứ nối lại. Xong thì máy khởi động lại, khoảng một phút sau web hiện **Trực tuyến**. Cài sẵn ở nhà rồi mới mang đi thì đánh dấu **Lưu luôn, không thử nối**.
4. Trên web vào máy đó, **Cài đặt**, làm lần lượt các bước **Hiệu chuẩn**. Cần một vật biết trước khối lượng, tốt nhất từ 500 g trở lên. Chưa xong bước 3 thì máy không cho bơm.
5. Vào **Người dùng**, giao máy cho người pha.

Không vào được Wi-Fi của máy thì cắm USB, mở Serial Monitor (115200), dán mã cài đặt có thêm `"wifi":"…","wifiPass":"…",` ngay sau dấu `{`.

## 4. Việc hay gặp

| Việc | Cách làm |
|---|---|
| Đổi Wi-Fi của máy | Lúc máy đang rảnh, giữ nút **BOOT** trên board ESP32 khoảng 4 giây rồi thả, vào lại trang cài đặt, để trống ô mã. Đổi ý thì tắt bật điện là máy về như cũ |
| Thay board ESP32, mất mã, nghi lộ khóa | Web: Cài đặt máy → **Cấp mã cài đặt mới**, rồi cài lại. Lịch sử vẫn nối tiếp. Board mới phải hiệu chuẩn lại |
| Bỏ hẳn một máy | Cài đặt máy → **Thu hồi máy** |
| Quên mật khẩu admin | `docker compose exec server colmix mat-khau admin` |
| Đổi địa chỉ server | Sửa `MQTT_HOST` trong `.env`, chạy lại `docker compose up -d server`, rồi cấp mã mới cho từng máy |
| Web báo mất số cân | Kiểm tra dây từ D10 của Nano sang IO16, nguồn của Nano, dây của cân. Cắm USB vào Nano xem còn ra số không |
| Web báo driver quá tải | Bơm hoặc motor khuấy bị kẹt, dây động cơ chạm nhau |
| Máy không lên Trực tuyến | Xem Serial Monitor của ESP32. Mã lỗi `-2`: không tới được server hoặc chứng chỉ không đúng. `5`: sai khóa hoặc máy đã bị thu hồi |

## 5. Sao lưu và khôi phục

Database nằm trong volume `colmix_du-lieu`. Server tự sao lưu mỗi ngày vào thư mục `sao-luu` trong đó, giữ 14 bản. Hỏng ổ cứng thì mất cả hai, nên hãy chép ra rồi cất ở máy khác:

```bash
docker compose cp server:/du-lieu/sao-luu .
```

`docker compose down` giữ nguyên dữ liệu. **`docker compose down -v` thì xóa hết, cả bản sao lưu.**

Bản sao lưu chứa mã băm mật khẩu và khóa của nơi cấp chứng chỉ. Giữ kín như giữ mật khẩu, và không commit lên git.

Khôi phục, giữ bản hỏng lại trong thư mục `hong`:

```bash
docker compose stop server
docker compose run --rm server sh -c \
  'mkdir hong && mv colmix.db* hong/ && cp sao-luu/colmix-2026-12-25.db colmix.db'
docker compose up -d server
```

Các máy tự nối lại. Những mẻ server đã nhận sau lần sao lưu đó sẽ mất. Mẻ còn trong flash của máy thì được gửi lên lại.

## 6. Nâng cấp

```bash
git pull && docker compose up -d --build server
```

Database tự nâng cấp, và bản cũ được chép ra `colmix.db.truoc-ban-<số>` cạnh nó. Muốn quay về bản cũ thì khôi phục file đó như trên và dùng lại code cũ.

Chuyển từ bản một máy, trước lần chạy đầu:

```bash
docker compose run --rm -T server sh -c 'cat > gouache-cmy.db' < gouache-cmy.db
```

Lần chạy đầu, server chép công thức và lịch sử sang `colmix.db`, file cũ giữ nguyên.

## 7. Biến môi trường

Đặt trong `.env` cạnh `compose.yaml`:

| Biến | Mặc định | Ý nghĩa |
|---|---|---|
| `MQTT_HOST` | `server` | Địa chỉ ghi trong mã cài đặt và trong chứng chỉ. Máy thật thì phải là địa chỉ trong mạng nội bộ hoặc tên miền |
| `MQTT_NGHE` | `127.0.0.1:8883` | Nơi mở cổng cho máy pha màu. `0.0.0.0:8883` để máy khác trong mạng nối vào |
| `WEB_NGHE` | `127.0.0.1:8080` | Nơi mở cổng web |
| `MAY_AO` | `3` | Số máy ảo thêm sẵn, chỉ để mô phỏng |
| `TRUST_PROXY` | tắt | `1` khi có Caddy phía trước |
| `RESTART` | `on-failure` | `unless-stopped` để tự chạy lại cả khi máy tính khởi động lại |
