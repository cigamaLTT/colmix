# COLMIX: máy pha màu IoT

Bài tập lớn IT4735 – IoT và Ứng dụng, nhóm TankSchordinger.

Chọn một màu trên web, máy bơm ba màu gốc C, M, Y (xanh lơ, hồng, vàng) vào khay theo số gam cân được rồi khuấy đều. Một server quản lý nhiều máy và nhiều người dùng, kèm lịch sử, cảnh báo và hiệu chuẩn từng máy.

![Bảng điều khiển khi máy vừa pha xong 100 g màu chàm](slides/ky-thuat/anh/web.jpg)

## Kết quả trên máy thật

Đo ngày 26/12/2026 với máy đã lắp xong, bằng cân của chính máy:

| | |
|---|---|
| **Mẻ pha** | 7 mẻ, bốn màu (cam, đỏ, chàm, xanh lá), từ 30 đến 200 g. Mỗi lần bơm lệch không quá 0,6 g; mẻ từ 100 g trở lên lệch tổng không quá 0,5% |
| **Cân** | Bốn vật mẫu từ 41 đến 260 g, lệch không quá 0,8 g |
| **Chưa đo trên máy** | Rút mạng, mất điện và tuột dây Nano giữa mẻ; dòng điện tiêu thụ |

## Chạy thử

Chỉ cần [Docker](https://docs.docker.com/engine/install/). Lần đầu cần Internet để tạo image, các lần sau thì không:

```bash
docker compose up
```

Mở http://localhost:8080. Lần chạy đầu, mật khẩu của `admin` hiện trên terminal. Muốn máy pha màu nối vào thì đặt địa chỉ server rồi thêm máy, theo [TRIEN-KHAI.md](simulation/TRIEN-KHAI.md). Ctrl+C là dừng, `docker compose down -v` là xóa hết dữ liệu. Sửa code rồi thì chạy `docker compose up --build`.

- Cách code hoạt động, topic MQTT: [simulation/README.md](simulation/README.md)
- Đặt server trong mạng nội bộ, lắp máy thật, sao lưu: [simulation/TRIEN-KHAI.md](simulation/TRIEN-KHAI.md)
- Vì sao thiết kế như vậy: [bao-cao/giai-thich-thiet-ke.md](bao-cao/giai-thich-thiet-ke.md)

## Thư mục

| Thư mục | Nội dung |
|---|---|
| [simulation/](simulation/) | Mã nguồn chính: firmware ESP32 (`esp32/`) và Arduino Nano (`nano/`), server Go và giao diện React (`server/`) |
| [bao-cao/](bao-cao/) | Báo cáo (LaTeX và PDF), viết trước khi lắp máy |
| [slides/](slides/) | `ky-thuat/` là slide báo cáo kỹ thuật với ảnh và số đo từ máy thật. `slides.tex` và `ban-ngan/` là bộ cũ, viết trước khi lắp máy |
| [vo-may/](vo-may/) | Vỏ máy bằng bìa carton: bản vẽ FreeCAD, mẫu cắt A4, hướng dẫn ghép, mô hình 3D |
| [phan-cung/](phan-cung/) | Kiểm tra board ESP32 thật và bơm qua DRV8833; kết quả ở `REPORT.txt`. `mach/` là sơ đồ mạch. Vừa ráp xong thì làm theo [tests/thu_mach/](phan-cung/tests/thu_mach/) |
| [ban-3-lo-dang-co/](ban-3-lo-dang-co/) | Bản cũ của code và slide, dùng ba lọ màu xanh trời, màu da, xanh cây |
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
cd slides && latexmk -xelatex -outdir=ky-thuat ky-thuat/slides.tex
```

Số liệu ba màu nằm trong `simulation/server/web/pha-mau.js`. Đo lại màu thì sửa `PAINTS`, chạy `node simulation/tinh-phan-xa.js` để tính các số còn lại, rồi chạy `node slides/tao-hinh-mau.js` để tạo lại hình trong slide và báo cáo.

Các lệnh trong `phan-cung/` chạy từ chính thư mục đó, ví dụ `./check.sh build`. Lần đầu cần cài Arduino core cho ESP32:

```bash
cd phan-cung && arduino-cli --config-file arduino-cli.yaml core install esp32:esp32@4.0.0
```

`arduino-cli.yaml` ghi đường dẫn tuyệt đối, sang máy khác phải sửa lại.
