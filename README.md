# COLMIX: máy pha màu IoT

Bài tập lớn IT4735 – IoT và Ứng dụng, nhóm TankSchordinger.

Chọn một màu trên web, ESP32 bơm ba màu gốc C, M, Y (xanh lơ, hồng, vàng) vào khay theo số gam cân được rồi khuấy đều. Một server quản lý nhiều máy và nhiều người dùng, kèm lịch sử, cảnh báo và hiệu chuẩn từng máy.

![Dashboard](simulation/docs/dashboard.png)

## Đã chạy thật tới đâu

| | |
|---|---|
| **Chạy thật** | Server, web, database, MQTT qua TLS, và toàn bộ logic của firmware (biên dịch cho Linux, chạy như một máy ảo) |
| **Giả lập** | Cân, cảm biến mức, bơm, khuấy, LCD, nút, Wi-Fi. Mọi số gam trong tài liệu là số của mô phỏng |
| **Chưa thử** | Firmware biên dịch được cho ESP32 thật nhưng chưa nạp vào board. Máy hoàn chỉnh chưa có |

## Chạy thử

Cần Linux, `g++`, thư viện OpenSSL (`libssl-dev`) và Go. Không cần Internet, trừ lần đầu Go tải thư viện:

```bash
cd simulation/may-ao && ./chay.sh
```

Mở http://localhost:8090. Lần chạy đầu, mật khẩu của `admin` hiện trên terminal. Ba máy ảo đã nối sẵn.

- Cách code hoạt động, kịch bản demo, topic MQTT: [simulation/README.md](simulation/README.md)
- Đặt server trong mạng nội bộ, lắp máy thật, sao lưu: [simulation/TRIEN-KHAI.md](simulation/TRIEN-KHAI.md)
- Vì sao thiết kế như vậy: [bao-cao/giai-thich-thiet-ke.md](bao-cao/giai-thich-thiet-ke.md)

## Thư mục

| Thư mục | Nội dung |
|---|---|
| [simulation/](simulation/) | Mã nguồn chính: firmware ESP32 (`wokwi/`), server Go và giao diện React (`server/`), máy ảo (`may-ao/`) |
| [bao-cao/](bao-cao/) | Báo cáo (LaTeX và PDF) |
| [slides/](slides/) | Slide và kịch bản thuyết trình; `ban-ngan/` là bản ngắn |
| [vo-may/](vo-may/) | Vỏ máy bằng bìa carton: bản vẽ FreeCAD, mẫu cắt A4, hướng dẫn ghép, mô hình 3D |
| [phan-cung/](phan-cung/) | Kiểm tra board ESP32 thật và bơm qua DRV8833; kết quả ở `REPORT.txt` |
| [ban-3-lo-dang-co/](ban-3-lo-dang-co/) | Bản cũ của mô phỏng và slide, dùng ba lọ màu xanh trời, màu da, xanh cây |
| [.github/workflows/](.github/workflows/) | Test tự động mỗi khi đẩy code lên GitHub |
| [scripts/](scripts/) | `publish_doc.sh`: đưa trang giải thích code lên server |

`chay-demo.sh` chạy bản mô phỏng và mở ra Internet qua server của nhóm, cần SSH key của server đó.

## Biên dịch lại

```bash
cd bao-cao && latexmk -xelatex bao-cao.tex
cd slides && latexmk -xelatex slides.tex
```

Số liệu ba màu nằm trong `simulation/server/web/pha-mau.js`. Đo lại màu thì sửa `PAINTS`, chạy `node simulation/tinh-phan-xa.js` để tính các số còn lại, rồi chạy `node slides/tao-hinh-mau.js` để tạo lại hình trong slide và báo cáo.

Các lệnh trong `phan-cung/` chạy từ chính thư mục đó, ví dụ `./check.sh build`. Lần đầu cần cài Arduino core cho ESP32:

```bash
cd phan-cung && arduino-cli --config-file arduino-cli.yaml core install esp32:esp32@4.0.0
```

`arduino-cli.yaml` ghi đường dẫn tuyệt đối, sang máy khác phải sửa lại.
