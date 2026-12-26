# Giải thích mọi quyết định thiết kế

Tài liệu ôn để trả lời câu hỏi. Mỗi dòng gồm: đã chọn gì, và vì sao.

- Dấu **(◦)**: code và báo cáo không ghi lý do, đây là cách giải thích hợp lý suy ra từ code. Nói được, nhưng đừng nói "nhóm em đã đo và thấy".
- Mục 12 là các điểm yếu thật. Đọc kỹ mục này nhất.

**Mục lục:** 1 Ý chính · 2 Kiến trúc · 3 Mạng · 4 Phần cứng · 5 Firmware · 6 Bơm đúng số gam · 7 Mất điện, tiết kiệm điện · 8 Màu sắc · 9 Server · 10 Dashboard · 11 Bảo mật, mô phỏng, triển khai · 12 Điểm yếu · 13 Bảng hằng số

---

## 1. Năm ý chính, từ đó suy ra gần hết

1. **Bật tắt bơm do ESP32 quyết định, không do server.** Mạng chậm hay đứt thì bơm vẫn tắt đúng lúc. Server chỉ gửi tỉ lệ và khối lượng. Nano chỉ đọc cảm biến, không quyết định gì.
2. **Đo bằng cân, không đo bằng thời gian.** Lưu lượng bơm thay đổi, còn số gam trên cân thì không phụ thuộc vào bơm.
3. **Thà không pha còn hơn pha sai.** Thiếu màu, chưa có khay, khay còn màu, mất số cân, vừa có điện lại: đều không bơm.
4. **Không mất bản ghi của mẻ.** Ghi vào flash trước, chỉ xóa khi server báo đã lưu vào database.
5. **Cùng một firmware ESP32 cho mô phỏng và máy thật.** Phần giả lập nằm ngoài, trong máy ảo: một Nano giả gửi số đúng định dạng của Nano thật.

---

## 2. Kiến trúc

| Quyết định | Vì sao |
|---|---|
| Chia 4 tầng: Perception, Network, Middleware, Application | Đổi một tầng mà không phải sửa tầng khác. Ví dụ thay toàn bộ giao diện bằng React mà firmware không phải sửa. |
| Có server đứng giữa web và ESP32 | Lưu lịch sử, kiểm tra đăng nhập, và không để lộ tài khoản MQTT ra trình duyệt. |
| Broker MQTT chạy **ngay trong server** (thư viện mochi-mqtt) | Thêm hay thu hồi máy có tác dụng ngay, không phải sửa file cấu hình rồi khởi động lại broker. Cả hệ thống là một file chạy. Đổi lại: server dừng thì broker cũng dừng, nhưng máy vẫn pha nốt mẻ dở và giữ kết quả trong flash. |
| Nhiều máy, mỗi máy một mã (`may-01`), một khóa, một nhóm topic riêng | Lệnh không thể đến nhầm máy, và lộ khóa một máy thì chỉ thu hồi máy đó. |
| Mọi máy dùng **chung một bản firmware** | Thứ riêng của từng máy (Wi-Fi, địa chỉ, khóa, hệ số cân) nằm trong flash, không nằm trong code. |
| Vẫn là một chương trình Go, không tách dịch vụ nhỏ | Vài chục máy thì một tiến trình là thừa sức, và dễ giải thích. |
| Gửi **tỉ lệ % và tổng gam**, ESP32 tự nhân ra số gam | Tỉ lệ là công thức, dùng lại được cho mọi cỡ mẻ. |
| Mảng 3 số luôn theo thứ tự C, M, Y ở mọi nơi | Firmware, server, web dùng chung một quy ước nên không nhầm màu. |
| Ba màu gốc là C, M, Y | Cyan, magenta, yellow là bộ ba màu gốc chuẩn khi trộn màu vẽ và mực in: mỗi màu chủ yếu hút một vùng đỏ, lục hoặc lam, nên trộn ra được nhiều màu. |

---

## 3. Mạng (Long)

### MQTT

| Quyết định | Vì sao |
|---|---|
| MQTT thay cho HTTP | Với HTTP, ESP32 phải hỏi liên tục mới biết có lệnh. MQTT đẩy lệnh xuống ngay. |
| Không dùng WebSocket cho ESP32 | Phải tự làm lại topic, QoS và báo mất kết nối, trong khi MQTT có sẵn. |
| Không dùng CoAP | Chạy trên UDP, ít thư viện và công cụ hơn. |
| Topic `colmix/<mã máy>/<loại tin>` | Nhìn topic là biết của máy nào. Server lấy mã máy từ topic chứ không tin nội dung tin. |
| 7 topic riêng thay vì một | Mỗi loại tin có QoS và quyền khác nhau. |
| Tin dạng JSON | Ba phía đều đọc được, nhìn bằng mắt được khi tìm lỗi. Đổi lại dài hơn nhị phân, nhưng mỗi tin chỉ vài trăm byte. |

### QoS từng topic

| Topic | QoS | Vì sao |
|---|---|---|
| `/cmd` | 1 | Mất lệnh Dừng là nguy hiểm. |
| `/telemetry` | 0 | Mất một tin thì nửa giây sau có tin mới. |
| `/result` | 0, tự gửi lại mỗi 3 giây | PubSubClient chỉ gửi được QoS 0. Tự gửi lại còn chắc hơn: QoS 1 chỉ báo tin đã tới broker, còn `ack` báo đã vào database. |
| `/status` | retained | Server nối sau vẫn biết ngay máy đang online hay offline. |
| `/log` | 0 | Chỉ để theo dõi, mất vài dòng không sao. |
| `/reply` | 0 | Máy nhận hay từ chối lệnh, kèm lý do. Mất thì web chờ 8 giây rồi báo bấm lại. |
| `/config` | 0 | Phiên bản firmware và hệ số hiệu chuẩn. Gửi lại mỗi lần nối. |

**QoS 1 có thể gửi trùng, sao không pha hai lần?** ESP32 so `commandId` với mẻ gần nhất, trùng thì bỏ. Kể cả lọt qua thì `busy` hoặc "khay còn màu" cũng chặn.

**Sao không dùng QoS 2?** Tốn thêm lượt trao đổi, mà việc chống trùng đã có mã lệnh lo.

### Kết nối

| Quyết định | Vì sao |
|---|---|
| Last Will `offline` | Máy mất điện thì không tự báo được, broker báo thay. |
| Keep alive 15 giây | Là mặc định của PubSubClient. Broker chờ 1,5 lần, nên phát hiện treo sau tối đa khoảng 22 giây. Kết nối bị đóng hẳn thì biết ngay. |
| Phiên sạch (clean session) | Lệnh gửi lúc máy offline bị bỏ. Nếu giữ lại thì vừa có mạng máy tự nhiên bơm, trong khi có thể không ai đứng đó. |
| Client ID chính là mã máy | Máy nối lại thì broker tự bỏ kết nối cũ còn treo. Broker bắt buộc client ID trùng tên tài khoản, nên máy khác không chiếm chỗ được. |
| Server chỉ gửi lệnh khi máy **đã đăng ký nghe** `/cmd` | Vừa nối mà chưa kịp đăng ký thì lệnh rơi mất trong khi web tưởng đã gửi. |
| TLS với CA riêng | Chỉ máy của mình nối vào, nên không cần mua chứng chỉ. Chứng chỉ CA nằm trong mã cài đặt; máy thấy chứng chỉ lạ thì không gửi khóa. |
| Nối lại sau 2 giây | Không dồn dập vào broker, mà vẫn nhanh với người dùng. (◦) |
| `setBufferSize(768)` | Mặc định PubSubClient chỉ 256 byte, tin JSON dài hơn sẽ bị bỏ. |
| Đổi trạng thái thì gửi ngay | Lúc rảnh gửi 5 giây một lần, nhưng web vẫn thấy thay đổi tức thì. |
| Giờ lấy từ NTP, năm < 2024 thì server dùng giờ của nó | ESP32 không giữ giờ khi tắt. Chưa lấy được giờ thì đồng hồ của nó ở năm 1970. |

---

## 4. Phần cứng (Tuấn Anh)

### Chọn linh kiện

| Linh kiện | Vì sao |
|---|---|
| Hai board: Nano đọc cảm biến, ESP32 lái bơm và lo mạng | HC-SR04 và HX711 chạy 5 V, nối thẳng vào Nano được. Chân ESP32 chỉ chịu khoảng 3,6 V, nối thẳng thì mỗi Echo phải có cầu chia áp. Đổi lại phải nuôi hai firmware và một dây UART. |
| Bơm nằm ở ESP32, không nằm ở Nano | Quy trình pha đã có sẵn và đã test trên ESP32, và ESP32 còn đủ chân PWM. |
| ESP32 | Có sẵn Wi-Fi, 2 lõi, nhiều PWM. Arduino Uno không có Wi-Fi. Raspberry Pi đắt hơn và chạy cả Linux nên không hợp việc bật tắt đúng thời điểm. |
| Load cell + HX711 | Điện áp load cell quá nhỏ, vi điều khiển không đọc trực tiếp được. HX711 vừa khuếch đại vừa đổi ra số 24 bit. |
| HC-SR04 đo mức | Không chạm vào màu nên không bị bẩn. Rẻ. |
| Bơm nhu động | Màu chỉ chạm vào ống, dễ rửa, hợp chất lỏng đặc. Dừng thì con lăn kẹp ống nên khó chảy ngược. |
| Không có màn hình và nút | Nhóm không có các linh kiện này, và web đã làm được mọi việc. Cái giá: mất mạng thì không pha được mẻ mới, và dừng gấp phải cắt điện. |
| DRV8833 | Chân ESP32 không đủ dòng cho động cơ. Mỗi module có 2 kênh; 3 bơm + 1 khuấy là 4 kênh, nên cần 2 module. |

### Chọn chân

| Chân | Vì sao |
|---|---|
| Bơm và khuấy ở 25, 27, 32, 33 của ESP32 | Xuất PWM được, và không phải chân quyết định chế độ khởi động (0, 2, 5, 12, 15). (◦) |
| UART vào ở 16 | Còn trống, không dính cổng USB (1, 3). (◦) |
| EEP của driver ở 26 | ESP32 chưa chạy hay đang reset thì chân này thấp, driver ngủ, động cơ tắt. |
| ULT của driver ở 13, `INPUT_PULLUP` | Driver chỉ kéo chân này xuống khi quá tải, nên cần điện trở kéo lên, dùng luôn loại có sẵn trong chip. |
| Nano gửi sang ESP32 qua D10 (`SoftwareSerial`), không dùng D1 | D1 chung với cổng USB. Tách ra thì vừa nạp code, xem số trên máy tính, vừa để nguyên dây sang ESP32 được. |

**Dây Nano sang ESP32:** Nano phát 5 V, qua cầu 1k/2k còn 3,3 V. Mức logic thì ESP32 vẫn đọc đúng nếu nối thẳng, nhưng 5 V vượt giới hạn điện áp của chân.

### Dòng số từ Nano (`parseFrame`)

- **Chỉ một chiều:** Nano không cần biết gì từ ESP32, nên khỏi dây và khỏi giao thức chiều ngược lại.
- **Dạng chữ, một dòng một lần đo:** cắm USB vào Nano là đọc được bằng mắt.
- **Có mã kiểm tra XOR:** dây chạy gần động cơ. Một ký tự hỏng có thể làm số cân vọt lên hàng triệu, không có mã thì ESP32 tưởng đã bơm đủ.
- **Quá 0,5 giây không có dòng đúng thì tắt bơm:** Nano gửi 10 lần/giây, nên lỡ vài dòng thì chưa sao. Tuột dây, Nano treo, cân hỏng đều lộ ra bằng im lặng, một luật lo cả ba.
- **Nano gửi số thô, không gửi gam:** hệ số hiệu chuẩn nằm một chỗ ở ESP32. Thay Nano thì không phải hiệu chuẩn lại.
- **Máy ảo để 1,5 giây thay cho 0,5:** khi test nó chạy nhanh gấp 5, máy tính bận một chút là báo nhầm.

### Đọc cân (`readHx711`, trên Nano)

- **24 xung lấy 24 bit, bit cao trước.** Đó là giao thức của HX711.
- **Xung thứ 25:** chọn kênh A, độ khuếch đại 128 cho lần đo sau.
- **Tắt ngắt trong lúc SCK ở mức cao:** giữ mức cao quá 60 µs thì HX711 ngủ.
- **`value -= 0x1000000`:** đổi số âm 24 bit sang 32 bit.
- **Chỉ đọc khi DT = LOW:** nghĩa là có số mới. DT dùng `INPUT_PULLUP`, nên đứt dây thì chân ở mức cao và Nano không gửi gì, không ra số giả.

### Đo mức

- **Chia 58:** âm thanh đi 0,0343 cm/µs, đi và về nên chia đôi, ra khoảng t/58 cm.
- **Ba lần liền không có sóng dội về thì báo hỏng cảm biến,** gửi mức −1. Một hai lần thì giữ số cũ, vì lỡ một lần là chuyện thường.
- **3 cm là đầy, không phải 0:** HC-SR04 không đo được dưới khoảng 2 cm. (◦)
- **Đo lần lượt từng ô:** để sóng của cảm biến này không lọt vào cảm biến kia.
- **Mỗi số cân đo kèm một cảm biến mức:** đo một cái mất tối đa 30 ms, kịp trước khi HX711 có số mới. Mức màu đổi chậm nên 0,3 giây cập nhật một lần là đủ.
- **Chừa 50 g:** để ống không hút phải không khí.
- **1% = 7,8 g:** chỉ là số ban đầu, ô 6,8 × 6,8 × 17 cm ≈ 786 cm³, coi 1 cm³ nặng 1 g. Máy thật nhập lại ở bước 5 của phần hiệu chuẩn.

### Hiệu chuẩn (`calibrate`)

Mỗi máy lắp một khác nên phải đo. Trang Cài đặt trên web hướng dẫn, máy tự đo rồi lưu vào flash.

| Bước | Máy tính gì | Vì sao |
|---|---|---|
| 1. Bàn cân trống | Mốc 0 | HX711 không ra 0 khi cân trống. |
| 2. Vật đã biết nặng bao nhiêu | Số HX711 cho mỗi gam | Hai điểm là đủ, vì load cell gần như tuyến tính. |
| 3. Khay rỗng | Khối lượng khay | Để biết chưa có khay, khay sạch hay còn màu. |
| 4. Bơm thử 30 g từng màu | Lượng chảy thêm sau khi tắt | Mỗi bơm, mỗi ống một khác. |
| 5. Nhập số gam chai đầy | Gam cho mỗi % mức | Để biết còn đủ màu không. |

- **Máy thật chưa qua bước 3 thì từ chối bơm:** cân sai thì bơm sai.
- **Lấy trung bình 10 lần trong 2 giây,** dao động quá 2% thì báo cân đang rung.
- **Bước 4 đi qua đúng quy trình pha thường** nên có đủ mọi kiểm tra an toàn, và có trong lịch sử.

---

## 5. Firmware (Tuấn Anh)

### Chia task

| Task | Lõi | Ưu tiên | Vì sao |
|---|---|---|---|
| `controlTask` | 1 | 3 | Tắt bơm trễ là hỏng mẻ, nên cao nhất. |
| `sensorTask` | 1 | 2 | Điều khiển cần số cân mới. |
| `mqttTask` | 0 | 1 | Nối lại mạng có thể mất vài giây. Để riêng lõi 0, cùng lõi với phần Wi-Fi của ESP32. |
| `loop()` | 1 | 1 | Chỉ xem nút BOOT và mã cài đặt dán qua USB. |

- **`mqttTask` có 12288 byte ngăn xếp, các task kia 4096:** vì nó xử lý JSON và bắt tay TLS. (◦)
- **`vTaskDelay` thay vì vòng lặp chờ:** nhường CPU cho task khác.

### Trao đổi giữa các task

| Quyết định | Vì sao |
|---|---|
| Lệnh pha đi qua **queue** | Chép an toàn cả gói lệnh. Không có lệnh thì `controlTask` ngủ, mỗi giây thức một lần để báo cho watchdog. |
| **Watchdog** 3 giây cho `controlTask` | Task giữ bơm mà treo thì bơm chạy mãi. ESP32 khởi động lại thì driver ngủ, và mẻ dở được ghi là mất điện. |
| Queue chỉ dài **1** | Máy chỉ pha một mẻ mỗi lúc. Không xếp hàng, vì pha xong phải có người đổ khay. |
| Lệnh Dừng dùng **cờ riêng**, không qua queue | `controlTask` đang bận pha nên không đọc queue. Cờ được xem mỗi 20 ms. |
| `volatile` | Buộc đọc giá trị mới từ bộ nhớ. Đọc ghi một số 32 bit trên ESP32 không bị cắt đôi, nên biến đơn không cần khóa. |
| Mutex cho danh sách kết quả và nhật ký | Đây là mảng, sửa nhiều bước, hai task cùng sửa thì hỏng. |
| Kiểm tra và đặt `busy` trong **cùng một khóa** (`jobLock`) | Hai lệnh đến cùng lúc thì chỉ một lệnh được nhận. |
| Nhật ký chép ra rồi mở khóa, xong mới gửi | Mạng treo thì `controlTask` vẫn ghi nhật ký được, không phải chờ. |
| Mỗi biến gần như chỉ một task ghi | Ví dụ `weight` chỉ `sensorTask` ghi, nơi khác chỉ đọc. |

### Quy trình một mẻ

`CHECK → TARE → PUMP_C → SETTLE → PUMP_M → SETTLE → PUMP_Y → SETTLE → STIR → DONE`

| Quyết định | Vì sao |
|---|---|
| CHECK chờ 1 giây | Chờ Nano gửi đủ số mới của 3 ô. |
| Chỉ kiểm tra màu mẻ này có dùng | Hết xanh thì vẫn pha được cam. |
| Kiểm tra **trước** khi bơm | Thiếu giữa chừng là hỏng cả mẻ. |
| Trừ bì mỗi mẻ | Bỏ đi khối lượng khay và chút màu còn dính. |
| Bơm lần lượt | Chỉ có một cân, bơm cùng lúc thì không biết mỗi màu được bao nhiêu. |
| Khuấy sau cùng | Rung làm cân đọc sai. |
| Hàm trả về `bool` | `false` là dừng, thoát dần ra ngoài. |
| `allMotorsOff()` đặt ở một chỗ, ngay sau `runJob()` | Mẻ kết thúc kiểu gì cũng đi qua đây, nên không sót động cơ nào. |

### Nhận biết khay

| Trạng thái | Điều kiện | Vì sao |
|---|---|---|
| `MISSING` | cân nhẹ hơn nửa khay rỗng | Cách xa cả hai phía, và đúng với mọi khay. Khay thật của nhóm chỉ nặng 55,8 g. |
| `DIRTY` | cân > 303 g | Chừa 3 g cho nhiễu và màu dính. |
| `CLEAN` | còn lại | Chỉ lúc này mới nhận lệnh. |

- **Dùng luôn cân** nên không cần thêm cảm biến khay.
- **Nhấc khay giữa mẻ thì dừng:** bơm tiếp là đổ ra bàn.
- **Nhấc khay lúc rảnh thì về IDLE:** coi như người dùng đã lấy màu đi.

### Khác

- **Mã `l-...` trong lịch sử cũ:** mẻ bấm bằng nút ở bản máy trước. Nay mọi mẻ đều từ web, mã `w-...`.
- **`millis() - start < duration`:** vẫn đúng khi bộ đếm quay về 0 sau khoảng 49 ngày.

---

## 6. Bơm đúng số gam: phần hay bị hỏi nhất

**Ý tưởng:** vòng điều khiển kín. Vừa bơm vừa cân, dùng số cân để quyết định bước tiếp.

1. Còn hơn 8 g: bơm nhanh, PWM 255.
2. Còn 8 g trở xuống: bơm chậm, PWM 100.
3. Còn 1,2 g: tắt. Màu chảy thêm sẽ bù vào.
4. Chờ 2 giây rồi mới ghi số gam thật.

**1,2 g ở đâu ra?** PWM 100 cho 100/255 × 10 ≈ 3,9 g/giây. Dòng tắt dần với hằng số thời gian 0,3 giây. Lượng chảy thêm là 3,9 × 0,3 ≈ 1,2 g.

**Vì sao kết quả thường dư 0,1–0,4 g?** Cân 0,1 giây mới có một số. Bơm chậm ra 3,9 g/giây, nên lúc ESP32 thấy đủ thì màu đã chảy thêm từ 0 đến 0,4 g. Phần tắt sớm 1,2 g bù được lượng chảy sau khi tắt, không bù được khoảng trễ này. Vì vậy mẻ đầu thường dư 0 đến 0,4 g, khớp với bảng kiểm thử. Các mẻ sau máy tự chỉnh về quanh 0.

**Máy tự chỉnh số tắt sớm (`learnStopEarly`).** 1,2 g chỉ đúng với bơm giả lập. Sau mỗi mẻ, máy đo phần chảy thêm tính từ mốc định tắt (gồm cả phần dư do cân đọc trễ một nhịp) rồi dịch **nửa đường** tới số đó, để một mẻ bất thường không kéo lệch hẳn. Chỉ nhận trong khoảng 0,3–3 g và chỉ học khi bơm từ 15 g trở lên. Thử trên mô phỏng với bơm mạnh gấp 1,6: mẻ đầu dư 1,34 g, từ mẻ thứ tư lệch không quá 0,35 g. Mỗi lần chạy một khác, vì ở mức bơm này riêng một nhịp cân đã là 0,6 g.

**Vì sao đổi tốc độ ở 8 g?** Khi giảm từ nhanh sang chậm, dòng chưa giảm ngay, dư khoảng (10 − 3,9) × 0,3 ≈ 1,8 g. Chừa 8 g là dư chỗ để dòng ổn định. (◦)

**Lượng nhỏ thì tắt sớm 60% số gam cần:** nếu cần 1 g mà tắt sớm 1,2 g thì bơm không chạy lần nào. Lượng nhỏ cũng chưa kịp chảy mạnh nên chảy thêm ít hơn.

**Phát hiện nghẹt:** 6 giây mà cân không tăng quá 1 g. Lúc đầu là 3 giây, đủ cho bơm giả lập. Bơm nhu động nhỏ thật có thể mất 2–3 giây mới ra 1 g ở tốc độ chậm, nên nới gấp đôi để không báo nhầm. Lưu lượng bơm thật chưa đo.

**Bơm chạy quá lâu thì sao?** Không cần giới hạn riêng: cứ 6 giây phải tăng hơn 1 g, nên mẻ nào cũng phải kết thúc.

**Vì sao không dùng PID?** Bơm chỉ thêm được, không rút lại được. Quan trọng là không vượt. PID có thể vượt rồi mới sửa, mà ở đây không sửa được.

**Vì sao không bơm bù khi thiếu vài phần mười gam?** Bơm bù một lượng quá nhỏ dễ thành vượt. (◦)

---

## 7. Mất điện và tiết kiệm điện (Long)

### Ghi trước, sửa sau

Mất điện thì chương trình không kịp làm gì. Vì vậy **vừa bắt đầu mẻ đã ghi sẵn "mất điện"**. Pha xong thì ghi đè bằng kết quả thật.

| Quyết định | Vì sao |
|---|---|
| Có điện lại không tự bơm tiếp | Không biết khay đã bị thay hay đổ đi chưa. |
| Lịch sử hiện "?" cho số gam | Số đã bơm chỉ nằm trong RAM nên mất. |
| Không ghi số gam liên tục vào flash | Flash có số lần ghi giới hạn. Hiện mỗi mẻ chỉ ghi 3 lần: bắt đầu, kết thúc, được xác nhận. |
| Lưu tối đa 40 mẻ, đầy thì **không nhận mẻ mới** | Bỏ mẻ cũ nhất là mất kết quả. Thà không pha. 40 mẻ khoảng 4 KB trong vùng NVS 20 KB. |
| Mỗi mẻ một ô riêng, kèm số thứ tự | Ghi mẻ này không đụng tới mẻ khác, nên mất điện lúc ghi thì nhiều nhất hỏng đúng ô đó. |
| Chỉ gửi mẻ cũ nhất, chờ `ack` rồi gửi mẻ kế | Đơn giản, đúng thứ tự, không dồn tin. |

### Tiết kiệm điện

| | Đang pha | Rảnh |
|---|---|---|
| CPU | 240 MHz | 80 MHz |
| Gửi trạng thái | 0,5 giây | 5 giây |
| Mạch lái động cơ | thức | ngủ |

- **80 MHz:** mức thấp nhất mà Wi-Fi còn chạy.
- **Modem sleep:** Wi-Fi ngủ giữa các lần router phát tín hiệu, vẫn giữ kết nối.
- **Không deep sleep:** Wi-Fi tắt thì không nhận được lệnh từ web.
- **Chưa đo dòng điện,** vì mô phỏng không có điện thật. Đừng nói con số tiết kiệm bao nhiêu %.

---

## 8. Từ màu ra số gam (Tuấn Anh)

### Đĩa màu

| Quyết định | Vì sao |
|---|---|
| Không cho nhập mã RGB | Nhiều mã RGB không pha được từ 3 lọ này. Đĩa chỉ hiện màu pha được. |
| Mỗi điểm trên đĩa **là** một tỉ lệ | Không phải giải bài toán ngược từ RGB ra tỉ lệ. |
| Góc là tông, khoảng cách tới tâm là độ rực | Hợp cách người ta nghĩ về màu. |
| Mép đĩa chỉ có 1–2 màu gốc | Trộn đủ 3 màu luôn làm màu xỉn đi. |
| Tâm là 64 : 24 : 12 | Tỉ lệ này ra RGB (108, 106, 106), gần như xám hoàn toàn. |
| 6 mốc quanh đĩa | Ba màu gốc và ba màu trộn ở giữa, nội suy thẳng giữa các mốc. |
| Bỏ phần dưới 2% | Mẻ 30 g thì 2% là 0,6 g, nhỏ hơn nữa thì sai số quá lớn. |
| Làm tròn, phần dư cộng vào màu nhiều nhất | Tổng luôn đúng 100, và ít làm lệch màu nhất. |

Có đúng **4.854** tỉ lệ nguyên thỏa điều kiện.

### Kubelka–Munk

**Vì sao không lấy trung bình RGB?** RGB là ánh sáng màn hình phát ra. Màu vẽ thì hút bớt ánh sáng. Xanh lơ + vàng 60 : 40, trung bình RGB ra xanh lá nhạt (102, 173, 127), Kubelka–Munk ra xanh lá rực hơn (104, 174, 84).

**Bốn bước, tính riêng ở 16 bước sóng:**
1. Lấy độ phản xạ R của từng màu.
2. Đổi ra K/S = (1 − R)² / 2R. R không cộng được, K và S thì cộng được.
3. Trộn theo lượng màu nhân độ tán xạ.
4. Đổi ngược ra R, rồi gom thành RGB theo chuẩn CIE 1931, ánh sáng D65, đường cong sRGB.

| Quyết định | Vì sao |
|---|---|
| 16 bước sóng, 400–700 nm, cách 20 nm | Phủ vùng mắt thấy, đủ mịn, mà vẫn nhẹ. |
| Suy đường phản xạ từ RGB (Burns) | Hãng không công bố số đo. Chọn đường trơn nhất cho ra đúng màu đó. |
| `SCATTER` = 0,3 / 0,211 / 1 | Là tỉ số độ sáng của từng màu so với vàng. Đây là **giả định**. |
| Tính trên trình duyệt | Kéo chuột là đổi màu ngay, không phải hỏi server. |

**Màu trên web có đúng không?** Gần đúng. RGB của cả ba lọ là ước lượng, chưa đo trên lọ thật. **Số gam thì không phụ thuộc vào ước lượng này.**

---

## 9. Server (Trung)

| Quyết định | Vì sao |
|---|---|
| Go | Ra một file chạy duy nhất. Có sẵn HTTP, JSON, gzip. Mỗi kết nối một goroutine rất nhẹ. |
| Mỗi file một nhiệm vụ | Danh sách nằm ở đầu `main.go`: `broker` gác cổng MQTT, `fleet` nói với các máy, `auth` đăng nhập, `api` nói với web, `hub` đẩy dữ liệu, `alerts` cảnh báo, `store` database. |
| Cấu hình bằng biến môi trường | Đổi broker, mật khẩu mà không sửa code. |
| Mặc định chỉ nghe `localhost` | Không lỡ mở ra mạng. |
| REST cho hành động, WebSocket cho dữ liệu chảy liên tục | REST có kết quả rõ ràng. Số gam đổi liên tục thì server tự đẩy. |
| Server tạo `commandId` ngẫu nhiên | Nhiều người pha cùng lúc cũng không trùng mã. |
| Máy ngoại tuyến thì trả lỗi 503 | Báo cho người dùng ngay, không giả vờ đã gửi. |

### Hub (WebSocket)

- **Nhớ trạng thái mới nhất:** mở web là thấy ngay, không đợi tối đa 5 giây.
- **Nhớ 100 dòng cho từng khung nhật ký riêng:** telemetry gửi liên tục, để chung thì đẩy mất dòng của khung khác.
- **Mỗi trang một hàng đợi 512 tin:** trang chậm không làm trang khác phải chờ. Hàng đầy thì ngắt, trang tự nối lại.
- **Lọc theo quyền ngay ở đây:** người pha chỉ nhận tin của máy được giao. Đổi quyền thì ngắt để trang nối lại với quyền mới.
- **Vẫn đọc từ trình duyệt dù nó không gửi gì:** để biết khi nào tab đóng.

### SQLite

| Quyết định | Vì sao |
|---|---|
| SQLite | Một file, không cần cài dịch vụ. Chỉ ghi khi có mẻ xong hay có người thao tác, nên vài chục máy vẫn nhẹ. Đã thử 20 máy ảo pha liên tục 8 phút, rút mạng ngẫu nhiên: 274 lệnh, đúng 274 mẻ trong lịch sử, RAM server 29 lên 42 MB. Cần nhiều server chạy song song thì mới phải đổi PostgreSQL. |
| `modernc.org/sqlite` | Viết hoàn toàn bằng Go, không cần trình biên dịch C. |
| `SetMaxOpenConns(1)` | SQLite chỉ cho một nơi ghi mỗi lúc, tránh lỗi "database is locked". |
| Khóa chính là cặp (máy, `command_id`) + `ON CONFLICT DO NOTHING` | ESP32 gửi lại bao nhiêu lần cũng chỉ một dòng (idempotent). |
| Lưu xong **mới** gửi `ack` | Ghi lỗi thì không `ack`, ESP32 sẽ gửi lại. |
| Truyền giá trị qua `?` | Chống chèn mã SQL. |
| Không lưu telemetry | Chỉ để xem trực tiếp, lưu thì phình database. |
| Nâng cấp theo bước (`migrate.go`), nhớ số bước trong `user_version` | Database cũ mở bằng bản mới thì tự thêm bảng, không mất dữ liệu. Trước khi nâng cấp chép ra một bản. |
| Sao lưu mỗi ngày bằng `VACUUM INTO`, giữ 14 bản | Chép file lúc đang ghi dở có thể ra bản hỏng. `VACUUM INTO` luôn ra bản đủ. |
| Giờ lưu dạng `2006-01-02 15:04:05` | Xếp theo chữ cũng đúng thứ tự thời gian. |

### Trả giao diện (`web.go`)

- **`go:embed`:** giao diện nằm trong file chạy, chép một file là đủ.
- **Nén gzip một lần lúc khởi động:** không phải nén lại mỗi lần tải.
- **Tên file có mã băm, ví dụ `index-3fa9c1.js`, giữ 1 năm:** sửa một ký tự thì tên đổi, trình duyệt phải tải bản mới.
- **Commit cả bản React đã build (`web/dist`):** chạy demo không cần cài Node.
- **Riêng trang chủ `no-cache`:** vì nó chứa mã phiên bản.

---

## 10. Dashboard (Trung)

| Quyết định | Vì sao |
|---|---|
| React + TypeScript | Bản một trang dùng JavaScript thuần là đủ. Nay có tám loại trang dùng chung nhiều phần, chia thành component thì không phải viết lại. TypeScript báo ngay khi web và server hiểu khác nhau về một loại tin. |
| Không thêm thư viện quản lý trạng thái hay giao diện | `useState` là đủ. Trạng thái một máy ghép bằng một hàm thuần `next()` trong `may.ts`, nên viết test được. |
| Địa chỉ trang nằm sau dấu `#` | Server không cần biết có những trang nào. |
| Web kiểm tra trước (`findProblem`) rồi khóa nút, ghi lý do | Người dùng biết sớm. **ESP32 vẫn kiểm tra lại**, vì web có thể đang giữ số cũ. |
| Một nút lớn, vừa Pha vừa Dừng | Đang pha thì chỉ cần Dừng, khỏi tìm. |
| 8 giây không thấy máy chạy thì báo bấm lại | Lệnh có thể bị máy bỏ qua, không để người dùng chờ mãi. |
| Bám theo telemetry, không tự đoán "đang pha" | Người khác bấm pha thì trang của mình cũng chuyển theo. |
| Đĩa màu bằng Canvas | Tô từng điểm ảnh, vẽ một lần lúc mở trang. |
| Biểu đồ bằng SVG | Nét đều, không vỡ khi phóng to. |
| Tô nền biểu đồ theo màu đang bơm | Nhìn là biết đoạn nào bơm màu nào. |
| Three.js để sẵn trong project, không lấy từ CDN | Không có Internet vẫn chạy. |
| Tải hình 3D riêng (`import()`) | Máy yếu không vẽ được 3D thì phần pha màu vẫn dùng được. |
| Chỉ vẽ lại 3D khi có thay đổi | Đỡ nóng máy, đỡ tốn pin. |
| Vùng quanh đĩa màu là xám trung tính, nền trang gần trắng | Nền có màu sẽ làm mắt nhìn sai màu đang chọn. |
| Màu xanh COLMIX chỉ dùng cho logo, nút, thanh tiến độ | Để không lấn màu đang chọn. |
| Chữ đen hoặc trắng tùy độ sáng nền | Luôn đọc được trên mọi màu. |
| Hoàn tác, Ctrl+Z, phím mũi tên trên đĩa | Chọn nhầm sửa được, không có chuột vẫn dùng được. |
| Kéo chuột một lần là một bước hoàn tác | Kéo đi qua hàng trăm màu, không phải bấm hoàn tác hàng trăm lần. |
| So tên màu không dấu | Máy gửi về "Xanh la", web tìm lại đúng "Xanh lá". |
| Đổi `đ` riêng khi bỏ dấu | Unicode không coi `đ` là `d` thêm dấu. |
| Tên màu tối đa 16 ký tự | Vừa mảng 17 byte trên ESP32 (1 byte kết thúc chuỗi). |
| Nhớ giờ bắt đầu trong `localStorage` | Tải lại trang giữa mẻ thì đồng hồ vẫn đúng. |
| Mất kết nối, 2 giây sau tự nối lại | Không phải tải lại trang. |
| Cỡ 30–300 g | Dưới 30 g thì vài phần mười gam sai số là đáng kể. 300 g chỉ cao khoảng 1,2 cm trong khay sâu 4 cm. (◦ với mức 300) |

---

## 11. Bảo mật, mô phỏng, triển khai (Trung)

### Bảo mật

| Quyết định | Vì sao |
|---|---|
| Hai vai trò: quản trị viên và người pha | Người pha chỉ thấy, điều khiển và đọc lịch sử các máy được giao. Kiểm tra ở server, web chỉ ẩn nút cho gọn. |
| Mật khẩu băm bằng **bcrypt** | Cố ý chậm, nên lộ database cũng khó dò. |
| Khóa của máy băm bằng SHA-256 | Khóa là 32 ký tự ngẫu nhiên, không dò được, nên không cần bcrypt. |
| Admin đầu tiên có mật khẩu ngẫu nhiên, phải đổi ngay | Không có mật khẩu mặc định để đoán. |
| Cookie `HttpOnly`, `SameSite=Strict`, `Secure` khi có HTTPS | JavaScript không đọc được; trang khác không dùng được; không gửi qua HTTP. |
| Phiên 7 ngày, lưu mã băm trong database | Khởi động lại server không phải đăng nhập lại. Khóa tài khoản hay đổi mật khẩu thì mất phiên ngay. |
| Tên không có thật vẫn chạy bcrypt | Không dò được tên người dùng bằng cách đo thời gian trả lời. |
| Sai 5 lần cho một tên từ một địa chỉ thì khóa 15 phút | Chặn dò mật khẩu mà kẻ khác không khóa được tài khoản của mình từ nơi khác. |
| `http.CrossOriginProtection` | Chặn trang web khác gửi yêu cầu ghi. |
| `Content-Security-Policy` | Lỡ lọt đoạn script lạ vào trang thì trình duyệt cũng không chạy. |
| Broker so khớp topic nguyên văn, kiểm tra cả Last Will | Máy A không nghe trộm được lệnh của máy B, và không nhờ broker báo thay cho B được. |
| Nhật ký quản trị | Biết ai đã thêm máy, đổi quyền, hiệu chuẩn. |

### Cài đặt lần đầu

| Quyết định | Vì sao |
|---|---|
| Máy tự phát Wi-Fi, mở trang ở `192.168.4.1` | Không cần cáp, không cần sửa code. Điện thoại nào cũng làm được. |
| Mật khẩu Wi-Fi đó sinh ngẫu nhiên một lần, in trên nhãn dán ở máy | Phải đứng cạnh máy mới cài được. Mật khẩu chỉ in ra cáp USB, không gửi lên nhật ký web. |
| Dán một **mã cài đặt** thay vì gõ từng ô | Có mã máy, khóa, địa chỉ và chứng chỉ CA, gõ tay thì chắc chắn sai. |
| Thử nối Wi-Fi ngay, nối được mới lưu | Máy không có màn hình. Lưu bừa mà sai mật khẩu thì máy chỉ im lặng, không ai biết vì sao. |
| Trang tự hỏi lại kết quả mỗi 2 giây | Thử nối thì sóng của ESP32 đổi kênh, điện thoại có thể rớt mạng vài giây, chờ một câu trả lời là mất. (◦) |
| Server tắt vẫn lưu Wi-Fi, chỉ nhắc | Server tắt không phải lỗi của Wi-Fi, máy sẽ tự thử lại. |
| Vào lại bằng cách giữ nút BOOT có sẵn trên board | Đổi Wi-Fi mà không cần máy tính. Chờ thả tay mới khởi động lại, vì bật lên mà BOOT bị giữ thì ESP32 có thể vào chế độ nạp code. |

### Cảnh báo (`alerts.go`)

- **Cứ 10 giây xem lại từng máy:** có chuyện thì mở cảnh báo, hết chuyện thì tự đóng. Không có trạng thái ẩn nào phải nhớ thêm.
- **Sắp hết màu khi còn dưới 150 g, thôi báo khi trên 200 g:** hai mức khác nhau để số đo dao động không làm báo đi báo lại.
- **Mất liên lạc quá 90 giây mới báo:** rớt mạng thoáng qua thì thôi.

### Mô phỏng

| Quyết định | Vì sao |
|---|---|
| Máy ảo chạy trên máy tính, đã bỏ Wokwi | Máy ảo chạy được nhiều máy cùng lúc và chạy tự động trong test. Bản Wokwi chỉ có một board theo mạch cũ. |
| Biên dịch **đúng file `sketch.ino`** | Demo chính là firmware, không phải một bản viết lại. Mã cài đặt đưa vào y như máy thật. |
| Giả lập thư viện cùng tên hàm | Firmware không biết mình đang chạy ở đâu. |
| Nút "Nhấc khay, Đổ màu, Đặt lại" chỉ đổi **số cân** | Máy vẫn phải tự đọc cân mà nhận ra, giống thật. |
| Dòng chảy giả lập tăng giảm dần | Để có hiện tượng chảy thêm, nếu không thì thuật toán tắt sớm không được thử. |

**Chạy thật:** logic firmware ESP32, cách đọc và kiểm tra dòng số từ Nano, MQTT, TLS, phân quyền, trang cài đặt, server, database, web.
**Giả lập:** Arduino Nano, cân, cảm biến, bơm, động cơ, xung nhịp, chia lõi và độ ưu tiên.

### Triển khai

- **SSH reverse tunnel:** máy demo sau router, bên ngoài không gọi vào được. Nó chủ động nối ra máy chủ, nên không cần mở cổng.
- **Caddy:** tự xin và gia hạn chứng chỉ HTTPS.
- **Docker:** máy nào có Docker là chạy được bằng một lệnh, khỏi cài Go, g++, OpenSSL. Server một container, mỗi máy ảo một container: tắt một máy ảo giống rút điện máy đó, các máy khác không ảnh hưởng.
- **Server tự thêm máy ảo lúc bật (`MAY_AO=3`):** danh sách máy được giữ trong bộ nhớ, nên chương trình khác ghi thẳng vào database thì server không biết.
- Cách đặt server trong mạng nội bộ, sao lưu, khôi phục: xem `simulation/TRIEN-KHAI.md`.

---

## 12. Điểm yếu thật và cách trả lời

Bị hỏi trúng thì nhận thẳng, rồi nói cách sửa. Tránh cãi.

### Từng là điểm yếu, nay đã sửa

Báo cáo và slides viết trước khi sửa, nên thầy cô có thể vẫn hỏi. Phần lớn có test tự động (`simulation/server/*_test.go`). Riêng khe hở hai lệnh đến cùng lúc quá nhỏ, nhóm chưa làm lỗi cũ xảy ra được, chỉ sửa theo lý thuyết.

| Trước đây | Bây giờ |
|---|---|
| Đứt dây cảm biến mức thì máy tưởng chai **đầy** | Ba lần không có sóng dội về thì báo hỏng, không pha màu đó |
| Gọi thẳng API pha 1500 g thì **lọt** | Server và ESP32 đều chỉ nhận 30–300 g, tỉ lệ cộng lại bằng 100 |
| Hai lệnh đến đúng cùng lúc thì có khe lọt cả hai | Kiểm tra và đặt `busy` trong cùng một khóa |
| Mạng treo thì `controlTask` có thể phải chờ nhật ký | Chép nhật ký ra rồi mới gửi |
| Một trình duyệt chậm làm người khác chờ tới 2 giây | Mỗi trang một hàng đợi riêng |
| Dò mật khẩu chỉ bị chậm lại 1 giây | Sai 5 lần thì khóa 15 phút |
| Trang web khác gửi được lệnh nhờ mật khẩu Basic | Bỏ Basic, kiểm tra nguồn yêu cầu |
| Đầy 20 mẻ thì **bỏ mẻ cũ nhất** | Đầy 40 mẻ thì không nhận mẻ mới |
| MQTT chưa có TLS | TLS, máy kiểm tra chứng chỉ |
| Lộ tài khoản ESP32 thì gửi được kết quả giả | Mỗi máy một khóa, thu hồi riêng được. Khóa bị lộ vẫn giả được **chính máy đó** cho tới khi thu hồi |
| 7,8 g/% và các hệ số cân viết cứng trong code | Hiệu chuẩn trên web, lưu trong flash từng máy |

### Vẫn còn

**Khóa của máy trong flash có an toàn không?**
Không, nếu kẻ khác cầm được board: flash chưa mã hóa, đọc bằng cáp USB là ra. Muốn chặn phải bật Flash Encryption, mà việc đó ghi eFuse, không quay lại được, nên nhóm không làm. Mất máy thì thu hồi khóa trên web.

**Trang cài đặt của máy dùng HTTP?**
Đúng. Đường truyền được Wi-Fi WPA2 của chính máy mã hóa, mật khẩu ngẫu nhiên, chỉ ghi trên nhãn dán ở máy.

**Server hỏng thì sao?**
Chỉ có một server. Hỏng thì không điều khiển từ xa được, máy chỉ pha nốt mẻ dở và giữ được 40 mẻ chưa gửi. Khôi phục từ bản sao lưu hằng ngày thì các máy tự nối lại, vì CA và khóa đều nằm trong database.

**Chứng chỉ hết hạn thì sao?**
CA có hạn 20 năm. ESP32 không kiểm tra ngày, để máy chạy được khi không có Internet để lấy giờ.

**Dừng khẩn cấp thế nào?**
Bấm Dừng trên web. Mất mạng thì lệnh đó không tới, phải cắt điện adapter. Đây là điểm yếu thật, nên thêm nút cắt thẳng nguồn động cơ.

**Tuột dây giữa hai board thì sao?**
Quá 0,5 giây không có dòng đúng thì ESP32 tắt bơm, báo mất số cân. Có test cho cả tuột dây lẫn dây nhiễu.

**Mất mạng có pha được không?**
Pha nốt được mẻ đang làm. Không bắt đầu được mẻ mới, vì máy không có nút.

**Chạy trên ESP32 thật chưa?**
Firmware pha màu đã **biên dịch được** cho ESP32 thật và Nano nhưng **chưa nạp vào board**. Mạch hai board mới có sơ đồ, chưa lắp. Vì vậy TLS, trang cài đặt và hiệu chuẩn mới chạy trên máy ảo. Nhóm đã thử riêng một board thật (CPU, RAM, flash, quét Wi-Fi và Bluetooth) và nạp bài test bơm qua DRV8833, xem `phan-cung/REPORT.txt`. Bài test bơm mới xác nhận tín hiệu ra chân, chưa xác nhận bơm quay.

**0,2 g có tin được không?**
Đó là sai số của thuật toán trên mô hình dòng chảy giả lập. Máy thật có nhiễu, rung, bọt khí nên sẽ lớn hơn. Máy ảo đã giả lập HX711 đo 10 lần/giây như thật, nên sai số lớn nhất là 0,44 g chứ không phải 0,2 g như bản trước.

---

## 13. Bảng hằng số

| Hằng số | Giá trị | Từ đâu |
|---|---|---|
| `FAST_SPEED` / `SLOW_SPEED` | 255 / 100 | Hết cỡ / khoảng 40%. Máy thật phải chỉnh. (◦) |
| `SLOW_WHEN_LEFT` | 8 g | Đủ chỗ cho dòng giảm tốc (mục 6). (◦) |
| `stopEarly` ban đầu | 1,2 g | 3,9 g/s × 0,3 s, sau đó máy tự chỉnh trong khoảng 0,3–3 g |
| `NO_FLOW_MS` | 6 giây | Gấp đôi thời gian bơm nhỏ cần để ra 1 g ở tốc độ chậm |
| `SETTLE_MS` | 2 giây | Gần 7 lần hằng số 0,3 s, dòng còn khoảng 0,1% |
| `STIR_MS` | 15 giây | Chọn tạm, máy thật phải thử. (◦) |
| `gramPerPercent` ban đầu | 7,8 | 6,8 × 6,8 × 17 cm chia 100, nhập lại khi hiệu chuẩn |
| `RESERVE_GRAM` | 50 g | Khoảng 6% chai |
| `trayGram` ban đầu | 300 g | Khay của mô phỏng, máy thật đo khi hiệu chuẩn |
| `TRAY_MIN_GRAM` / `TRAY_DIRTY_GRAM` | 100 / 3 g | Mục 5, Nhận biết khay |
| `scalePerGram` ban đầu | 1000 | Cỡ của load cell 2 kg với HX711, máy thật đo khi hiệu chuẩn |
| `SCALE_LOST_MS` | 0,5 giây | Bằng 5 lần đo liền của Nano |
| `DRIVER_START_MS` | 1 giây | Động cơ vừa quay thì dòng vọt lên cao, không tính là quá tải |
| `DRIVER_FAULT_MS` | 0,3 giây | Sau giây đầu mà driver báo lỗi liền chừng này thì dừng. Từng dính trên máy thật khi chưa bỏ giây đầu. |
| `HANG_MS` | 3 giây | Hạn của watchdog. (◦) |
| `MAX_RESULTS` | 40 | Khoảng 4 KB flash |
| Chu kỳ vòng điều khiển | 20 ms | Nhanh hơn chu kỳ đọc cân, lệnh Dừng có tác dụng ngay |
| Gửi lại kết quả | 3 giây | Đủ cho server ghi và trả `ack` |
