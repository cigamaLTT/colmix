# COLMIX: máy pha màu IoT

Bài tập lớn IT4735 – IoT và Ứng dụng, nhóm TankSchordinger.

Chọn một màu trên web, máy bơm ba màu gốc C, M, Y (xanh lơ, hồng, vàng) vào khay theo số gam cân được rồi khuấy đều. Một server quản lý nhiều máy và nhiều người dùng, kèm lịch sử, cảnh báo và hiệu chuẩn từng máy.

![Dashboard](simulation/docs/dashboard.png)

## Đã chạy thật tới đâu

| | |
|---|---|
| **Chạy thật** | Server, web, database, MQTT qua TLS, và toàn bộ logic của firmware (biên dịch cho Linux, chạy như một máy ảo) |
| **Giả lập** | Arduino Nano, cân, cảm biến mức, bơm, khuấy, Wi-Fi. Mọi số gam trong tài liệu là số của mô phỏng |
| **Chưa thử** | Firmware biên dịch được cho ESP32 và Nano thật nhưng chưa nạp vào board. Mạch mới có trên giấy, máy chưa lắp |

## Chạy thử

Chỉ cần [Docker](https://docs.docker.com/engine/install/). Lần đầu cần Internet để tạo image, các lần sau thì không:

```bash
docker compose up
```

Mở http://localhost:8080. Lần chạy đầu, mật khẩu của `admin` hiện trên terminal. Ba máy ảo đã nối sẵn. Ctrl+C là dừng, `docker compose down -v` là xóa hết dữ liệu. Sửa code rồi thì chạy `docker compose up --build`.

- Cách code hoạt động, kịch bản demo, topic MQTT: [simulation/README.md](simulation/README.md)
- Đặt server trong mạng nội bộ, lắp máy thật, sao lưu: [simulation/TRIEN-KHAI.md](simulation/TRIEN-KHAI.md)
- Vì sao thiết kế như vậy: [bao-cao/giai-thich-thiet-ke.md](bao-cao/giai-thich-thiet-ke.md)

## Thư mục

| Thư mục | Nội dung |
|---|---|
| [simulation/](simulation/) | Mã nguồn chính: firmware ESP32 (`esp32/`) và Arduino Nano (`nano/`), server Go và giao diện React (`server/`), máy ảo (`may-ao/`) |
| [bao-cao/](bao-cao/) | Báo cáo (LaTeX và PDF) |
| [slides/](slides/) | Slide và kịch bản thuyết trình; `ban-ngan/` là bản ngắn |
| [vo-may/](vo-may/) | Vỏ máy bằng bìa carton: bản vẽ FreeCAD, mẫu cắt A4, hướng dẫn ghép, mô hình 3D |
| [phan-cung/](phan-cung/) | Kiểm tra board ESP32 thật và bơm qua DRV8833; kết quả ở `REPORT.txt`. `mach/` là sơ đồ mạch, bản nháp chưa lắp. Vừa ráp xong thì làm theo [tests/thu_mach/](phan-cung/tests/thu_mach/) |
| [ban-3-lo-dang-co/](ban-3-lo-dang-co/) | Bản cũ của mô phỏng và slide, dùng ba lọ màu xanh trời, màu da, xanh cây |
| [.github/workflows/](.github/workflows/) | Test tự động mỗi khi đẩy code lên GitHub |
| [scripts/](scripts/) | `publish_doc.sh`: đưa trang giải thích code lên server |

Đưa bản đang chạy lên Internet qua server của nhóm (cần SSH key của server đó):

```bash
docker compose -f compose.yaml -f compose.demo.yaml up
```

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
