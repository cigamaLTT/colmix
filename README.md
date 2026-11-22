# COLMIX: máy pha màu IoT

Bài tập lớn IT4735 – IoT và Ứng dụng, nhóm TankSchordinger.

Chọn một màu trên web, ESP32 bơm ba màu gốc C, M, Y (xanh lơ, hồng, vàng) vào khay theo số gam cân được rồi khuấy đều. Phần pha màu hiện chạy bằng mô phỏng, chưa có máy thật.

![Dashboard](simulation/docs/dashboard.png)

## Chạy thử

Cần Linux, `g++`, `openssl` và Go:

```bash
cd simulation/may-ao && ./chay.sh
```

Mở http://localhost:8080, đăng nhập `admin` / `admin`. Cách chạy trên Wokwi, kịch bản demo và topic MQTT: xem [simulation/README.md](simulation/README.md).

## Thư mục

| Thư mục | Nội dung |
|---|---|
| [simulation/](simulation/) | Mã nguồn chính: firmware ESP32 (`wokwi/`), server Go và dashboard (`server/`), bản chạy trên máy tính (`may-ao/`) |
| [bao-cao/](bao-cao/) | Báo cáo (LaTeX và PDF) |
| [slides/](slides/) | Slide và kịch bản thuyết trình; `ban-ngan/` là bản ngắn |
| [vo-may/](vo-may/) | Vỏ máy bằng bìa carton: bản vẽ FreeCAD, mẫu cắt A4, hướng dẫn ghép, mô hình 3D |
| [phan-cung/](phan-cung/) | Kiểm tra board ESP32 thật và bơm qua DRV8833; kết quả ở `REPORT.txt` |
| [ban-3-lo-dang-co/](ban-3-lo-dang-co/) | Bản cũ của mô phỏng và slide, dùng ba lọ màu xanh trời, màu da, xanh cây |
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
