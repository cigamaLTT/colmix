# Giải thích mọi quyết định thiết kế

Tài liệu ôn để trả lời câu hỏi. Mỗi dòng gồm: đã chọn gì, và vì sao.

- Dấu **(◦)**: code và báo cáo không ghi lý do, đây là cách giải thích hợp lý suy ra từ code. Nói được, nhưng đừng nói "nhóm em đã đo và thấy".
- Mục 12 là các điểm yếu thật. Đọc kỹ mục này nhất.

**Mục lục:** 1 Ý chính · 2 Kiến trúc · 3 Mạng · 4 Phần cứng · 5 Firmware · 6 Bơm đúng số gam · 7 Mất điện, tiết kiệm điện · 8 Màu sắc · 9 Server · 10 Dashboard · 11 Bảo mật, mô phỏng, triển khai · 12 Điểm yếu · 13 Bảng hằng số

---

## 1. Năm ý chính, từ đó suy ra gần hết

1. **Bật tắt bơm do ESP32 quyết định, không do server.** Mạng chậm hay đứt thì bơm vẫn tắt đúng lúc. Server chỉ gửi tỉ lệ và khối lượng.
2. **Đo bằng cân, không đo bằng thời gian.** Lưu lượng bơm thay đổi, còn số gam trên cân thì không phụ thuộc vào bơm.
3. **Thà không pha còn hơn pha sai.** Thiếu màu, chưa có khay, khay còn màu, vừa có điện lại: đều không bơm.
4. **Không mất bản ghi của mẻ.** Ghi vào flash trước, chỉ xóa khi server báo đã lưu vào database.
5. **Cùng một firmware cho mô phỏng và máy thật.** Phần giả lập được tách riêng và ghi rõ trong code, để sau này bỏ đi dễ.

---

## 2. Kiến trúc

| Quyết định | Vì sao |
|---|---|
| Chia 4 tầng: Perception, Network, Middleware, Application | Đổi một tầng mà không phải sửa tầng khác. Ví dụ đổi broker công cộng sang broker riêng chỉ cần đổi địa chỉ và tài khoản. |
| Có server đứng giữa web và ESP32 | Lưu lịch sử, kiểm tra đăng nhập, và không để lộ tài khoản MQTT ra trình duyệt. |
| Có broker đứng giữa server và ESP32 | Hai bên không cần biết địa chỉ của nhau, không cần chung mạng. Cả hai chủ động nối ra nên không phải mở cổng router. |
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
| Tiền tố `phamau-k7q2x9/01` | `k7q2x9` là chuỗi ngẫu nhiên để không đụng người khác trên broker công cộng. `01` là số máy, để sau này thêm máy `02`. |
| 5 topic riêng thay vì một | Mỗi loại tin có QoS và quyền khác nhau. |
| Tin dạng JSON | Ba phía đều đọc được, nhìn bằng mắt được khi tìm lỗi. Đổi lại dài hơn nhị phân, nhưng mỗi tin chỉ vài trăm byte. |

### QoS từng topic

| Topic | QoS | Vì sao |
|---|---|---|
| `/cmd` | 1 | Mất lệnh Dừng là nguy hiểm. |
| `/telemetry` | 0 | Mất một tin thì nửa giây sau có tin mới. |
| `/result` | 0, tự gửi lại mỗi 3 giây | PubSubClient chỉ gửi được QoS 0. Tự gửi lại còn chắc hơn: QoS 1 chỉ báo tin đã tới broker, còn `ack` báo đã vào database. |
| `/status` | retained | Server nối sau vẫn biết ngay máy đang online hay offline. |
| `/log` | 0 | Chỉ để theo dõi, mất vài dòng không sao. |

**QoS 1 có thể gửi trùng, sao không pha hai lần?** ESP32 so `commandId` với mẻ gần nhất, trùng thì bỏ. Kể cả lọt qua thì `busy` hoặc "khay còn màu" cũng chặn.

**Sao không dùng QoS 2?** Tốn thêm lượt trao đổi, mà việc chống trùng đã có mã lệnh lo.

### Kết nối

| Quyết định | Vì sao |
|---|---|
| Last Will `offline` | Máy mất điện thì không tự báo được, broker báo thay. |
| Keep alive 15 giây | Là mặc định của PubSubClient. Broker chờ 1,5 lần, nên phát hiện treo sau tối đa khoảng 22 giây. Kết nối bị đóng hẳn thì biết ngay. |
| Phiên sạch (clean session) | Lệnh gửi lúc máy offline bị bỏ. Nếu giữ lại thì vừa có mạng máy tự nhiên bơm, trong khi có thể không ai đứng đó. |
| Client ID có phần ngẫu nhiên | Hai client trùng ID thì broker đá một bên ra. |
| Nối lại sau 2 giây | Không dồn dập vào broker, mà vẫn nhanh với người dùng. (◦) |
| `setBufferSize(768)` | Mặc định PubSubClient chỉ 256 byte, tin JSON dài hơn sẽ bị bỏ. |
| Đổi trạng thái thì gửi ngay | Lúc rảnh gửi 5 giây một lần, nhưng web vẫn thấy thay đổi tức thì. |
| Giờ lấy từ NTP, năm < 2024 thì server dùng giờ của nó | ESP32 không giữ giờ khi tắt. Chưa lấy được giờ thì đồng hồ của nó ở năm 1970. |

---

## 4. Phần cứng (Tuấn Anh)

### Chọn linh kiện

| Linh kiện | Vì sao |
|---|---|
| ESP32 | Có sẵn Wi-Fi, 2 lõi, nhiều PWM. Arduino Uno không có Wi-Fi. Raspberry Pi đắt hơn và chạy cả Linux nên không hợp việc bật tắt đúng thời điểm. |
| Load cell + HX711 | Điện áp load cell quá nhỏ, ESP32 không đọc trực tiếp được. HX711 vừa khuếch đại vừa đổi ra số 24 bit. |
| HC-SR04 đo mức | Không chạm vào màu nên không bị bẩn. Rẻ. |
| Bơm nhu động | Màu chỉ chạm vào ống, dễ rửa, hợp chất lỏng đặc. Dừng thì con lăn kẹp ống nên khó chảy ngược. |
| LCD 20×4 qua I2C | Chỉ tốn 2 chân. Mất mạng vẫn xem được trạng thái. |
| 3 nút trên máy | Mất mạng vẫn pha được, và có nút Dừng ngay tại chỗ. |
| DRV8833 (dự kiến) | Chân ESP32 không đủ dòng cho động cơ. Mỗi module có 2 kênh; 3 bơm + 1 khuấy là 4 kênh, nên cần 2 module. |

### Chọn chân

| Chân | Vì sao |
|---|---|
| Echo và công tắc nghẹt ở 34, 35, 36, 39 | Các chân này chỉ làm ngõ vào được, nên để dành cho ngõ vào. |
| Bơm và khuấy ở 25, 27, 32, 33 | Xuất PWM được, và không phải chân quyết định chế độ khởi động (0, 2, 5, 12, 15). (◦) |
| LCD ở 21, 22 | Chân I2C mặc định của ESP32. |
| Nút dùng `INPUT_PULLUP`, bấm = LOW | Dùng điện trở có sẵn trong chip, không phải lắp thêm. |

**Echo 5 V:** HC-SR04 trả tín hiệu 5 V, ESP32 chỉ chịu 3,3 V. Máy thật phải có cầu phân áp. Trên Wokwi thì không cần.

### Đọc cân (`readHx711`)

- **24 xung lấy 24 bit, bit cao trước.** Đó là giao thức của HX711.
- **Xung thứ 25:** chọn kênh A, độ khuếch đại 128 cho lần đo sau.
- **Vùng găng (`portENTER_CRITICAL`):** nếu chân SCK bị giữ ở mức cao quá 60 µs thì HX711 ngủ. Vì vậy không cho việc khác chen vào giữa.
- **`value -= 0x1000000`:** đổi số âm 24 bit sang 32 bit.
- **Chỉ đọc khi DT = LOW:** nghĩa là có số mới. Chưa có thì dùng số cũ, không đứng chờ.

### Đo mức

- **Chia 58:** âm thanh đi 0,0343 cm/µs, đi và về nên chia đôi, ra khoảng t/58 cm.
- **3 cm là đầy, không phải 0:** HC-SR04 không đo được dưới khoảng 2 cm. (◦)
- **Đo lần lượt từng ô:** để sóng của cảm biến này không lọt vào cảm biến kia.
- **Đọc cân 5 lần mới đo mức 1 lần:** cân quan trọng hơn khi đang bơm, còn mức màu đổi chậm.
- **Chừa 50 g:** để ống không hút phải không khí.
- **1% = 7,8 g:** ô 6,8 × 6,8 × 17 cm ≈ 786 cm³, coi 1 cm³ nặng 1 g.

---

## 5. Firmware (Tuấn Anh)

### Chia task

| Task | Lõi | Ưu tiên | Vì sao |
|---|---|---|---|
| `controlTask` | 1 | 3 | Tắt bơm trễ là hỏng mẻ, nên cao nhất. |
| `sensorTask` | 1 | 2 | Điều khiển cần số cân mới. |
| `mqttTask` | 0 | 1 | Nối lại mạng có thể mất vài giây. Để riêng lõi 0, cùng lõi với phần Wi-Fi của ESP32. |
| `loop()` | 1 | 1 | Nút và LCD chậm vài chục ms không ai thấy. |

- **`mqttTask` có 8192 byte ngăn xếp, các task kia 4096:** vì nó xử lý JSON và mạng. (◦)
- **`vTaskDelay` thay vì vòng lặp chờ:** nhường CPU cho task khác.

### Trao đổi giữa các task

| Quyết định | Vì sao |
|---|---|
| Lệnh pha đi qua **queue** | Chép an toàn cả gói lệnh. Không có lệnh thì `controlTask` ngủ hẳn. |
| Queue chỉ dài **1** | Máy chỉ pha một mẻ mỗi lúc. Không xếp hàng, vì pha xong phải có người đổ khay. |
| Lệnh Dừng dùng **cờ riêng**, không qua queue | `controlTask` đang bận pha nên không đọc queue. Cờ được xem mỗi 20 ms. |
| `volatile` | Buộc đọc giá trị mới từ bộ nhớ. Đọc ghi một số 32 bit trên ESP32 không bị cắt đôi, nên biến đơn không cần khóa. |
| Mutex cho danh sách kết quả và nhật ký | Đây là mảng, sửa nhiều bước, hai task cùng sửa thì hỏng. |
| Mỗi biến gần như chỉ một task ghi | Ví dụ `weight` chỉ `sensorTask` ghi, nơi khác chỉ đọc. |

### Quy trình một mẻ

`CHECK → TARE → PUMP_C → SETTLE → PUMP_M → SETTLE → PUMP_Y → SETTLE → STIR → DONE`

| Quyết định | Vì sao |
|---|---|
| CHECK chờ 1 giây | Lúc rảnh đo thưa, phải chờ đo lại đủ 3 ô. |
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
| `MISSING` | cân < 100 g | Khay rỗng nặng 300 g, nên 100 g cách xa cả hai phía. |
| `DIRTY` | cân > 303 g | Chừa 3 g cho nhiễu và màu dính. |
| `CLEAN` | còn lại | Chỉ lúc này mới nhận lệnh. |

- **Dùng luôn cân** nên không cần thêm cảm biến khay.
- **Nhấc khay giữa mẻ thì dừng:** bơm tiếp là đổ ra bàn.
- **Nhấc khay lúc rảnh thì về IDLE:** coi như người dùng đã lấy màu đi.

### Nút và LCD

- **`justPressed` chỉ trả true một lần mỗi lần nhấn:** giữ nút không bị tính nhiều lần.
- **`delay(50)` trong `loop()`:** bỏ qua hiện tượng nảy tiếp điểm.
- **Nút Dừng do `controlTask` tự đọc mỗi 20 ms,** không đợi `loop()`.
- **LCD không dấu:** bộ chữ của màn hình không có tiếng Việt.
- **`%-20s`:** chèn dấu cách để xóa chữ cũ, không dùng `clear()` vì sẽ nháy. (◦)
- **5 màu cài sẵn, mỗi mẻ 150 g:** mất mạng vẫn dùng được.
- **Mã `local-...` cho mẻ bấm tại máy:** phân biệt với `web-...`, và mẻ này vẫn vào lịch sử.
- **`millis() - start < duration`:** vẫn đúng khi bộ đếm quay về 0 sau khoảng 49 ngày.

---

## 6. Bơm đúng số gam: phần hay bị hỏi nhất

**Ý tưởng:** vòng điều khiển kín. Vừa bơm vừa cân, dùng số cân để quyết định bước tiếp.

1. Còn hơn 8 g: bơm nhanh, PWM 255.
2. Còn 8 g trở xuống: bơm chậm, PWM 100.
3. Còn 1,2 g: tắt. Màu chảy thêm sẽ bù vào.
4. Chờ 2 giây rồi mới ghi số gam thật.

**1,2 g ở đâu ra?** PWM 100 cho 100/255 × 10 ≈ 3,9 g/giây. Dòng tắt dần với hằng số thời gian 0,3 giây. Lượng chảy thêm là 3,9 × 0,3 ≈ 1,2 g.

**Vì sao kết quả thường thiếu 0,1–0,2 g?** Mô phỏng tính theo từng bước 50 ms, nên thực ra chỉ chảy thêm khoảng 0,98 g, hụt 0,22 g so với 1,2 g. Mặt khác, mỗi lần đọc cân cách nhau 50 ms, trong lúc đó chảy thêm tới 0,2 g. Cộng lại thì lệch từ khoảng −0,2 đến 0 g, khớp với bảng kiểm thử.

**Vì sao đổi tốc độ ở 8 g?** Khi giảm từ nhanh sang chậm, dòng chưa giảm ngay, dư khoảng (10 − 3,9) × 0,3 ≈ 1,8 g. Chừa 8 g là dư chỗ để dòng ổn định. (◦)

**Lượng nhỏ thì tắt sớm 60% số gam cần:** nếu cần 1 g mà tắt sớm 1,2 g thì bơm không chạy lần nào. Lượng nhỏ cũng chưa kịp chảy mạnh nên chảy thêm ít hơn.

**Phát hiện nghẹt:** 3 giây mà cân không tăng quá 1 g. Bơm chậm nhất cũng ra 1 g trong chưa tới 1 giây, nên 3 giây không báo nhầm. Cân bị treo khi đang bơm thì cũng rơi vào lỗi này và bơm tắt.

**Vì sao không dùng PID?** Bơm chỉ thêm được, không rút lại được. Quan trọng là không vượt. PID có thể vượt rồi mới sửa, mà ở đây không sửa được.

**Vì sao không bơm bù khi thiếu 0,2 g?** Bơm bù một lượng quá nhỏ dễ thành vượt. 0,2 g đã đủ tốt. (◦)

---

## 7. Mất điện và tiết kiệm điện (Long)

### Ghi trước, sửa sau

Mất điện thì chương trình không kịp làm gì. Vì vậy **vừa bắt đầu mẻ đã ghi sẵn "mất điện"**. Pha xong thì ghi đè bằng kết quả thật.

| Quyết định | Vì sao |
|---|---|
| Có điện lại không tự bơm tiếp | Không biết khay đã bị thay hay đổ đi chưa. |
| Lịch sử hiện "?" cho số gam | Số đã bơm chỉ nằm trong RAM nên mất. |
| Không ghi số gam liên tục vào flash | Flash có số lần ghi giới hạn. Hiện mỗi mẻ chỉ ghi 3 lần: bắt đầu, kết thúc, được xác nhận. |
| Lưu tối đa 20 mẻ, đầy thì bỏ mẻ cũ nhất | Mỗi mẻ 104 byte, 20 mẻ khoảng 2 KB, vừa vùng NVS nhỏ của ESP32. |
| Ghi danh sách trước, ghi số lượng sau | Mất điện đúng giữa hai lần ghi khi đang xóa thì chỉ gửi trùng một mẻ, mà server đã chống trùng. |
| Chỉ gửi mẻ cũ nhất, chờ `ack` rồi gửi mẻ kế | Đơn giản, đúng thứ tự, không dồn tin. |

### Tiết kiệm điện

| | Đang pha | Rảnh |
|---|---|---|
| CPU | 240 MHz | 80 MHz |
| Đọc cân | 50 ms | 200 ms |
| Gửi trạng thái | 0,5 giây | 5 giây |
| Đèn LCD | bật | tắt sau 1 phút |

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
| 6 file theo nhiệm vụ | `main` cấu hình, `mqtt` nói với ESP32, `api` nói với web, `hub` đẩy dữ liệu, `store` database, `web` giao diện. |
| Cấu hình bằng biến môi trường | Đổi broker, mật khẩu mà không sửa code. |
| Mặc định chỉ nghe `localhost` | Không lỡ mở ra mạng. |
| REST cho hành động, WebSocket cho dữ liệu chảy liên tục | REST có kết quả rõ ràng. Số gam đổi liên tục thì server tự đẩy. |
| Server tạo `commandId` | Một nơi cấp mã, theo mili giây. |
| Mất broker thì trả lỗi 503 | Báo cho người dùng ngay, không giả vờ đã gửi. |

### Hub (WebSocket)

- **Nhớ trạng thái mới nhất:** mở web là thấy ngay, không đợi tối đa 5 giây.
- **Nhớ 100 dòng cho từng khung nhật ký riêng:** telemetry gửi liên tục, để chung thì đẩy mất dòng của khung khác.
- **Hạn gửi 2 giây:** trình duyệt quá chậm thì ngắt.
- **Vẫn đọc từ trình duyệt dù nó không gửi gì:** để biết khi nào tab đóng.

### SQLite

| Quyết định | Vì sao |
|---|---|
| SQLite | Một file, không cần cài dịch vụ. Một máy pha, vài người dùng là đủ. Nhiều máy thì đổi PostgreSQL. |
| `modernc.org/sqlite` | Viết hoàn toàn bằng Go, không cần trình biên dịch C. |
| `SetMaxOpenConns(1)` | SQLite chỉ cho một nơi ghi mỗi lúc, tránh lỗi "database is locked". |
| `command_id` là khóa chính + `INSERT OR IGNORE` | ESP32 gửi lại bao nhiêu lần cũng chỉ một dòng (idempotent). |
| Lưu xong **mới** gửi `ack` | Ghi lỗi thì không `ack`, ESP32 sẽ gửi lại. |
| Truyền giá trị qua `?` | Chống chèn mã SQL. |
| Không lưu telemetry | Chỉ để xem trực tiếp, lưu thì phình database. |
| File tên `gouache-cmy.db` | Bản trước có cột khác (t, h, v). `CREATE TABLE IF NOT EXISTS` không sửa bảng đã có, nên dùng file mới. |
| Giờ lưu dạng `2006-01-02 15:04:05` | Xếp theo chữ cũng đúng thứ tự thời gian. |

### Trả giao diện (`web.go`)

- **`go:embed`:** giao diện nằm trong file chạy, chép một file là đủ.
- **Nén gzip một lần lúc khởi động:** không phải nén lại mỗi lần tải.
- **Địa chỉ có mã băm `/v/<mã>/app.js`, giữ 1 năm:** sửa một ký tự thì mã đổi, trình duyệt phải tải bản mới.
- **Riêng trang chủ `no-cache`:** vì nó chứa mã phiên bản.

---

## 10. Dashboard (Trung)

| Quyết định | Vì sao |
|---|---|
| JavaScript thuần, không framework | Một trang, ít trạng thái, không cần bước đóng gói. |
| Trạng thái ở vài biến, một hàm `render()` vẽ lại tất cả | Các phần không mâu thuẫn nhau. |
| Web kiểm tra trước (`findProblem`) rồi khóa nút, ghi lý do | Người dùng biết sớm. **ESP32 vẫn kiểm tra lại**, vì web có thể đang giữ số cũ. |
| Một nút lớn, vừa Pha vừa Dừng | Đang pha thì chỉ cần Dừng, khỏi tìm. |
| 8 giây không thấy máy chạy thì báo bấm lại | Lệnh có thể bị máy bỏ qua, không để người dùng chờ mãi. |
| Bám theo telemetry, không tự đoán "đang pha" | Bấm từ nút trên máy thì web cũng chuyển theo. |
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
| Cỡ 30–300 g | Dưới 30 g thì 0,2 g sai số là đáng kể. 300 g chỉ cao khoảng 1,2 cm trong khay sâu 4 cm. (◦ với mức 300) |

---

## 11. Bảo mật, mô phỏng, triển khai (Trung)

### Bảo mật

| Quyết định | Vì sao |
|---|---|
| Kiểm tra đăng nhập bọc ngoài toàn bộ server | Trang, API, WebSocket đều qua một cửa, không sót. |
| Basic rồi phát cookie | Safari không gửi lại mật khẩu khi mở WebSocket. |
| Cookie `HttpOnly`, `SameSite=Strict`, `Secure` khi có HTTPS | JavaScript không đọc được; trang khác không dùng được; không gửi qua HTTP. |
| Mã phiên ngẫu nhiên, đổi khi khởi động | Không đoán được. Khởi động lại là mọi phiên cũ hết hạn. |
| So sánh thời gian không đổi | Không dò được mật khẩu bằng cách đo thời gian trả lời. |
| Sai thì chờ 1 giây | Dò chậm lại. |
| Hai tài khoản MQTT, quyền ngược nhau | Lộ tài khoản `esp32` thì không gửi lệnh được, vì nó chỉ được **đọc** `/cmd`. |
| Mật khẩu MQTT sinh mới mỗi lần chạy | Không nằm trong mã nguồn. |
| Broker chỉ nghe `127.0.0.1` | Bù cho việc chưa có TLS. |

### Mô phỏng

| Quyết định | Vì sao |
|---|---|
| Có thêm bản chạy trên máy tính ngoài Wokwi | Wokwi cần mạng và broker công cộng, tab ẩn đi là chạy chậm. |
| Biên dịch **đúng file `sketch.ino`** | Demo chính là firmware, không phải một bản viết lại. `sed` chỉ đổi địa chỉ broker và tài khoản. |
| Giả lập thư viện cùng tên hàm | Firmware không biết mình đang chạy ở đâu. |
| Nút "Nhấc khay, Đổ màu, Đặt lại" chỉ đổi **số cân** | Máy vẫn phải tự đọc cân mà nhận ra, giống thật. |
| Dòng chảy giả lập tăng giảm dần | Để có hiện tượng chảy thêm, nếu không thì thuật toán tắt sớm không được thử. |

**Chạy thật:** logic firmware, MQTT, phân quyền, server, database, web.
**Giả lập:** cân, cảm biến, bơm, động cơ, LCD, nút, xung nhịp, chia lõi và độ ưu tiên.

### Triển khai

- **SSH reverse tunnel:** máy demo sau router, bên ngoài không gọi vào được. Nó chủ động nối ra máy chủ, nên không cần mở cổng.
- **Caddy:** tự xin và gia hạn chứng chỉ HTTPS.

---

## 12. Điểm yếu thật và cách trả lời

Bị hỏi trúng thì nhận thẳng, rồi nói cách sửa. Tránh cãi.

### Báo cáo chưa ghi, nên dễ bị bất ngờ

**Cảm biến mức bị đứt dây thì sao?**
Hiện máy hiểu là **đầy 100%**. Không có tín hiệu thì `pulseIn` trả 0, tính ra 0 cm. Còn một lớp chặn: bơm 3 giây cân không tăng thì tắt. Cách sửa: thấy 0 thì báo lỗi cảm biến.

**Chai tròn hay ô vuông?**
Hình 3D vẽ chai tròn, nhưng 7,8 g/% tính cho ô vuông 68 × 68 mm. Chai tròn bán kính 3,15 cm thì chỉ khoảng 5,3 g/%, tức là máy **tưởng còn nhiều hơn thật**. Máy thật phải đo lại số này. Số gam pha ra không sai, vì lấy từ cân.

**`SameSite=Strict` chặn được trang web khác gửi lệnh chưa?**
Chưa hẳn. Cookie thì chặn được, nhưng trình duyệt còn nhớ mật khẩu Basic và có thể tự gửi kèm. Đã thử: server nhận yêu cầu ghi có nguồn từ trang khác. Cách sửa: kiểm tra nguồn yêu cầu, Go có sẵn `http.CrossOriginProtection`. Riêng WebSocket thì đã kiểm tra nguồn.

**Chờ 1 giây có chặn được dò mật khẩu không?**
Chỉ làm chậm. Gửi nhiều yêu cầu song song thì mỗi cái chờ riêng. Cách sửa: giới hạn số lần theo địa chỉ IP.

**Một trình duyệt chậm có ảnh hưởng người khác không?**
Có, tối đa 2 giây một lần. Hub gửi lần lượt từng trình duyệt trong một khóa, quá 2 giây thì ngắt trình duyệt đó. Cách sửa: mỗi trình duyệt một hàng đợi riêng. Bơm không bị ảnh hưởng.

**Mạng treo có thật sự không ảnh hưởng `controlTask`?**
Bơm thì không. Nhưng `mqttTask` giữ khóa nhật ký trong lúc gửi, nên nếu mạng treo, `controlTask` có thể phải chờ khi ghi một dòng nhật ký. Các dòng đó đều ghi lúc bơm đã tắt. Riêng động cơ khuấy có thể chạy lâu hơn một chút. Cách sửa: chép nhật ký ra rồi mở khóa, xong mới gửi.

**Bấm nút trên máy đúng lúc web gửi lệnh thì sao?**
Hai task cùng kiểm tra `busy` rồi mới đặt, nên về lý thuyết có một khe rất nhỏ để lọt cả hai. Cách sửa: kiểm tra và đặt trong cùng một khóa.

### Báo cáo đã ghi

**Gọi thẳng API pha 5000 g?**
Server không chặn. ESP32 báo thiếu màu nên không bơm. Nhưng nếu chia đều khoảng 1500 g cho ba màu thì **lọt**, mà khay chỉ chứa khoảng 980 ml. Cách sửa: kiểm tra 30–300 g ở cả server và ESP32.

**Nút Dừng có phải nút dừng khẩn cấp không?**
Không. Nó do phần mềm đọc, ESP32 treo thì mất tác dụng. Máy thật nên có nút cắt thẳng nguồn động cơ.

**MQTT chưa có TLS?**
Đúng. Broker chỉ mở trong máy demo. ESP32 ở nơi khác thì phải bật.

**Lộ tài khoản ESP32?**
Không gửi lệnh được, nhưng gửi được trạng thái và kết quả giả.

**Chạy trên ESP32 thật chưa?**
Firmware pha màu thì **chưa**. Nhóm đã thử riêng một board thật (CPU, RAM, flash, quét Wi-Fi và Bluetooth) và nạp bài test bơm qua DRV8833, xem `phan-cung/REPORT.txt`. Bài test bơm mới xác nhận tín hiệu ra chân, chưa xác nhận bơm quay.

**0,2 g có tin được không?**
Đó là sai số của thuật toán trên mô hình dòng chảy giả lập. Máy thật có nhiễu, rung, bọt khí nên sẽ lớn hơn. HX711 thật thường chỉ đo 10 lần/giây, mỗi lần cách 100 ms, nên riêng chỗ này đã lệch khoảng 0,4 g.

---

## 13. Bảng hằng số

| Hằng số | Giá trị | Từ đâu |
|---|---|---|
| `FAST_SPEED` / `SLOW_SPEED` | 255 / 100 | Hết cỡ / khoảng 40%. Máy thật phải chỉnh. (◦) |
| `SLOW_WHEN_LEFT` | 8 g | Đủ chỗ cho dòng giảm tốc (mục 6). (◦) |
| `STOP_EARLY` | 1,2 g | 3,9 g/s × 0,3 s |
| `NO_FLOW_MS` | 3 giây | Dài hơn nhiều so với lúc bơm bình thường |
| `SETTLE_MS` | 2 giây | Gần 7 lần hằng số 0,3 s, dòng còn khoảng 0,1% |
| `STIR_MS` | 15 giây | Chọn tạm, máy thật phải thử. (◦) |
| `GRAM_PER_PERCENT` | 7,8 | 6,8 × 6,8 × 17 cm chia 100 |
| `RESERVE_GRAM` | 50 g | Khoảng 6% chai |
| `TRAY_GRAM` | 300 g | Giả định, máy thật cân một lần rồi điền |
| `TRAY_MIN_GRAM` / `TRAY_DIRTY_GRAM` | 100 / 3 g | Mục 5, Nhận biết khay |
| `HX711_PER_GRAM` | 0,42 | Load cell 5 kg của Wokwi |
| `MAX_RESULTS` | 20 | Khoảng 2 KB flash |
| Chu kỳ vòng điều khiển | 20 ms | Nhanh hơn chu kỳ đọc cân, bấm Dừng thấy tức thì |
| Gửi lại kết quả | 3 giây | Đủ cho server ghi và trả `ack` |
