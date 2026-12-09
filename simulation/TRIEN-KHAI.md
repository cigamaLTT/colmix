# Triển khai COLMIX

Dành cho người đặt server và lắp máy. Cần một máy Linux luôn bật (máy tính cũ hoặc Raspberry Pi là đủ), cùng mạng với các máy pha màu. Không cần Internet sau khi đã biên dịch.

Phần server dưới đây đã chạy thử trên một máy tính với máy ảo. Phần lắp ESP32 thật **chưa thử trên board**.

## 1. Đặt server

```bash
cd simulation/server && go build -o ~/colmix/colmix .
```

Tạo `~/colmix/chay.sh`, thay `192.168.1.10` bằng địa chỉ của máy đặt server. Nên đặt địa chỉ này cố định trên router, vì các máy pha màu ghi nhớ nó.

```bash
#!/usr/bin/env bash
cd "$(dirname "$0")"
umask 077                    # database có khóa, chỉ tài khoản này đọc được
export ADDR=localhost:8080 MQTT_ADDR=:8883 MQTT_HOST=192.168.1.10 TRUST_PROXY=1
./colmix
```

```bash
bash ~/colmix/chay.sh
```

Mật khẩu lần đầu của `admin` hiện trên terminal, đăng nhập xong phải đổi. Để yên cửa sổ đó, bấm Ctrl+C là dừng server. Server tắt thì các máy vẫn pha nốt mẻ đang làm và gửi kết quả khi nối lại được.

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

1. Biên dịch và nạp firmware. Mọi máy dùng chung một bản:
   ```bash
   ./bien-dich-esp32.sh cai     # một lần, khoảng 7 GB
   ./bien-dich-esp32.sh
   arduino-cli --config-file .arduino/arduino-cli.yaml upload --fqbn esp32:esp32:esp32 \
     --input-dir .arduino/build -p /dev/ttyUSB0
   ```
2. Trên web bấm **Thêm máy**, chép mã cài đặt. Mã chỉ hiện một lần.
3. Cắm điện cho máy. LCD hiện tên Wi-Fi `COLMIX-…` và mật khẩu. Dùng điện thoại vào Wi-Fi đó, mở http://192.168.4.1, nhập Wi-Fi của nơi đặt máy (loại 2,4 GHz) và dán mã. Máy khởi động lại, LCD hiện `ONLINE`.
4. Trên web vào máy đó, **Cài đặt**, làm lần lượt các bước **Hiệu chuẩn**. Cần một vật biết trước khối lượng, tốt nhất từ 500 g trở lên. Chưa xong bước 3 thì máy không cho bơm.
5. Vào **Người dùng**, giao máy cho người pha.

Không vào được Wi-Fi của máy thì cắm USB, mở Serial Monitor (115200), dán mã cài đặt có thêm `"wifi":"…","wifiPass":"…",` ngay sau dấu `{`.

## 4. Việc hay gặp

| Việc | Cách làm |
|---|---|
| Đổi Wi-Fi của máy | Giữ nút **Chọn màu** trong lúc cắm điện, vào lại trang cài đặt, để trống ô mã |
| Thay board ESP32, mất mã, nghi lộ khóa | Web: Cài đặt máy → **Cấp mã cài đặt mới**, rồi cài lại. Lịch sử vẫn nối tiếp. Board mới phải hiệu chuẩn lại |
| Bỏ hẳn một máy | Cài đặt máy → **Thu hồi máy** |
| Quên mật khẩu admin | `cd ~/colmix && ./colmix mat-khau admin` |
| Đổi địa chỉ server | Sửa `MQTT_HOST`, khởi động lại, rồi cấp mã mới cho từng máy |
| LCD hiện `OFFLINE` | Xem Serial Monitor. Mã lỗi `-2`: không tới được server hoặc chứng chỉ không đúng. `5`: sai khóa hoặc máy đã bị thu hồi |

## 5. Sao lưu và khôi phục

Server tự sao lưu mỗi ngày vào `sao-luu/colmix-<ngày>.db` cạnh database, giữ 14 bản. Hỏng ổ cứng thì mất cả hai, nên hãy chép thư mục này sang máy khác, ví dụ bằng `rsync`.

Bản sao lưu chứa mã băm mật khẩu và khóa của nơi cấp chứng chỉ. Giữ kín như giữ mật khẩu, và không commit lên git.

Khôi phục: bấm Ctrl+C để dừng server, rồi

```bash
cd ~/colmix
mkdir hong && mv colmix.db* hong/                # giữ bản hỏng lại, đừng xóa vội
cp sao-luu/colmix-2026-12-25.db colmix.db
bash chay.sh
```

Các máy tự nối lại. Những mẻ server đã nhận sau lần sao lưu đó sẽ mất. Mẻ còn trong flash của máy thì được gửi lên lại.

## 6. Nâng cấp

Dừng server, thay file `colmix`, bật lại. Database tự nâng cấp, và bản cũ được chép ra `colmix.db.truoc-ban-<số>`. Muốn quay về bản cũ thì dùng lại file đó cùng file `colmix` cũ.

Chuyển từ bản một máy: đặt biến `OLD_DB` là đường dẫn tới `gouache-cmy.db`. Lần chạy đầu, server chép công thức và lịch sử sang `colmix.db`, file cũ giữ nguyên.

## 7. Biến môi trường

| Biến | Mặc định | Ý nghĩa |
|---|---|---|
| `ADDR` | `localhost:8080` | Địa chỉ web |
| `MQTT_ADDR` | `localhost:8883` | Địa chỉ nghe của broker. `:8883` để máy khác trong mạng nối vào |
| `MQTT_HOST` | `127.0.0.1` | Địa chỉ ghi trong mã cài đặt và trong chứng chỉ |
| `MQTT_PORT` | theo `MQTT_ADDR` | Cổng ghi trong mã cài đặt, khi router hay đường hầm đổi cổng |
| `DB` | `colmix.db` | File database |
| `OLD_DB` | `gouache-cmy.db` | Database của bản một máy, chỉ đọc khi chưa có `DB` |
| `BACKUP_DIR` | `sao-luu` cạnh `DB` | Nơi để bản sao lưu |
| `ADMIN_PASSWORD` | ngẫu nhiên | Mật khẩu admin lúc tạo lần đầu, vẫn phải đổi |
| `TRUST_PROXY` | tắt | `1` khi có Caddy phía trước |

`simulation/may-ao/chay.sh` đặt sẵn các biến này để chạy thử, với cổng 8090 và 18884.
