# Thử mạch lúc vừa ráp

Làm lần lượt, đạt bước này mới sang bước sau. Sơ đồ và bảng chân: [../../mach/](../../mach/). Bài thử này đã chạy đúng trên phần cứng giả lập, **chưa chạy trên board thật**.

## 1. Nano, cân, siêu âm (chưa cần 9 V)

Nạp `simulation/nano/nano.ino`, mở Serial Monitor **38400**. Phải thấy khoảng 10 dòng mỗi giây, dạng `301250 1 870*0B`.

| Làm | Phải thấy |
|---|---|
| Đặt vật lên cân | Số đầu dòng đổi hẳn |
| Đưa tay lại gần từng siêu âm | Số thứ ba giảm. Số thứ hai (0, 1, 2) cho biết là cảm biến nào |

Không có dòng nào: HX711 chưa có điện hoặc hở dây DT, SCK. Số thứ ba luôn là 0: siêu âm đó hở dây hoặc đảo Trig với Echo.

## 2. Đo điện áp (chưa nối driver với ESP32)

| Đo | Phải được |
|---|---|
| Ngõ ra XL4016, trước khi nối driver | 9,0 V. Quá 11,8 V là cháy driver |
| Điểm giữa con 1k và 2k, lúc Nano đang chạy, chưa nối IO16 | Không quá 3,4 V |
| Chân EEP và ULT của từng driver khi đã có 9 V | Không quá 3,3 V. Cao hơn thì **đừng nối vào ESP32** |
| GND của adapter, Nano, ESP32, hai driver | Thông nhau |

## 3. ESP32, driver, bơm

Rút dây 5 V của ESP32 rồi mới cắm USB. Nạp bài thử:

```bash
cd simulation
make esp32-cai     # một lần, khoảng 7 GB
make thu-mach
arduino-cli --config-file .arduino/arduino-cli.yaml upload --fqbn esp32:esp32:esp32 \
  --input-dir .arduino/build-thu-mach -p /dev/ttyUSB0
```

Mở Serial Monitor **115200**, chọn gửi kèm xuống dòng (New Line). Gõ lệnh:

| Lệnh | Để làm gì |
|---|---|
| `so` | Xem số từ Nano. "Dòng hỏng" gần như không được tăng |
| `bom 1 255 3`, rồi 2, 3 | Từng bơm quay đúng 3 giây, đúng ống màu. Quay ngược thì đổi hai dây động cơ |
| `khuay 3` | Motor khuấy quay |
| `goc`, rồi đặt vật 500 g, rồi `can 500` | Cân ra gam |
| `do 1`, rồi 2, 3 | Đo g/giây với nước. **Chép lại hai số của mỗi bơm**, cần để chỉnh firmware |
| `lap 1 100` | Bật tắt 100 lần lúc phát Wi-Fi. Phải hiện `ĐẠT`. ESP32 tự reset thì lần bật sau nó báo ở lần thứ mấy và có phải sụt nguồn không |

Động cơ đang chạy mà cần dừng thì nhấn Enter. Có mùi khét, driver nóng bỏng tay thì rút điện adapter ngay.

## 4. Nạp firmware chính

Xong hết thì làm theo [simulation/TRIEN-KHAI.md](../../../simulation/TRIEN-KHAI.md), mục 3.
