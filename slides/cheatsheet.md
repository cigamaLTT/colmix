# Cheatsheet: hiểu bản chất từng phần

Lời nói lúc thuyết trình nằm ở `kich-ban.md`. File này để hiểu vì sao, học trước khi lên.

| Người | Slide | Nội dung |
|---|---|---|
| **Long** (Network) | 1–9 | Giới thiệu, kiến trúc, MQTT, mất mạng, mất điện, tiết kiệm điện |
| **Tuấn Anh** (Perception) | 10–24 | Cân, cảm biến, công thức màu, firmware, bơm, phát hiện lỗi |
| **Trung** (Middleware, Application) | 25–34 | Server, database, bảo mật, kết quả thử, dashboard, demo |

**Cả ba phải nắm một ý:** ESP32 tự điều khiển việc pha. Server và web chỉ gửi lệnh rồi xem kết quả. Vì vậy mất mạng máy vẫn pha đúng và vẫn tự dừng khi có lỗi.

---

## LONG: slide 1–9

**Ý chính:** mạng và điện có thể mất bất cứ lúc nào, nên hệ thống phải vẫn đúng khi chuyện đó xảy ra.

### Broker để làm gì (slide 3, 4)
Broker giống bưu điện. ESP32 và server đều tự nối tới broker, không nối thẳng với nhau. Nhờ vậy ESP32 nằm sau Wi-Fi nhà vẫn nhận được lệnh, và hai bên không cần biết địa chỉ của nhau.

- **Publish** là gửi tin vào một topic. **Subscribe** là đăng ký nhận tin của topic đó.
- **Không dùng HTTP** vì HTTP phải hỏi mới được trả lời, ESP32 sẽ phải hỏi "có lệnh chưa?" liên tục.

### QoS (slide 5)
Chọn QoS bằng cách hỏi: mất tin này thì có sao không?

- **Trạng thái, QoS 0:** mất cũng được, khi pha nửa giây sau có tin mới.
- **Lệnh, QoS 1:** không được mất lệnh Dừng. QoS 1 gửi lại khi chưa được xác nhận, nên tin có thể tới hai lần. ESP32 so mã lệnh để không pha hai lần.
- **Kết quả, QoS 0 nhưng ESP32 tự gửi lại mỗi 3 giây.** QoS 1 chỉ chắc tin đã tới broker. Ở đây cần chắc tin đã vào database, nên phải đợi chính server gửi `ack`.

### Mất mạng (slide 7)
- **Last Will:** lúc kết nối, ESP32 gửi trước cho broker một tin "offline". ESP32 mất kết nối thì broker phát tin đó thay.
- **Vì sao tới 22 giây:** ESP32 hẹn cứ 15 giây có liên lạc một lần. Broker chờ gấp 1,5 lần, tức 22,5 giây, rồi mới coi là mất.
- **Lệnh gửi lúc offline bị bỏ:** nếu giữ lại, máy có mạng sẽ tự bơm khi không ai đứng đó.

### Mất điện (slide 8)
Lúc mất điện thì không kịp ghi gì. Cho nên ghi trước "mất điện" ngay khi bắt đầu, pha xong mới sửa thành kết quả thật. Nếu có điện lại mà bản ghi vẫn là "mất điện" thì biết mẻ đó bị cắt ngang.

### Tiết kiệm điện (slide 9)
Lúc rảnh thì chạy chậm lại và gửi thưa hơn, nhưng vẫn giữ Wi-Fi để nhận lệnh. Deep sleep tắt Wi-Fi nên không dùng được.

**Số cần nhớ:** keep alive 15 giây; thử nối lại MQTT mỗi 2 giây; gửi trạng thái 0,5 giây khi pha, 5 giây khi rảnh; CPU 240 xuống 80 MHz; flash giữ tối đa 20 mẻ.

---

## TUẤN ANH: slide 10–24

**Ý chính:** không tin vào thời gian bơm, chỉ tin vào cân. Vừa bơm vừa cân, đủ thì tắt.

### Cân (slide 11)
Load cell bị đè thì cong, điện trở đổi, sinh ra điện áp rất nhỏ. HX711 khuếch đại rồi đổi thành số. Số đó chưa phải gam:

> gam = (số đọc − số lúc không có vật) / hệ số hiệu chuẩn

Hệ số có được bằng cách đặt lên một vật đã biết khối lượng. **Trừ bì** là trừ khối lượng khay, để chỉ còn phần màu.

### Mức màu (slide 12)
Đo thời gian tiếng vang đi và về, nhân tốc độ âm thanh rồi **chia 2** vì sóng đi hai lượt. Càng xa mặt màu thì chai càng cạn. Cảm biến này chỉ để biết còn đủ màu hay không, còn số gam bơm thì do cân quyết định.

### Màu ra số gam (slide 13)

> số gam mỗi màu = cỡ mẻ × phần trăm màu đó

Cam 0 : 30 : 70, mẻ 150 g: hồng 45 g, vàng 105 g. **Máy chỉ cần phép tính này để bơm.** Kubelka–Munk ở các slide sau chỉ để web hiện trước màu, có sai thì số gam vẫn đúng.

### Công thức màu (slide 14–19)
Màu vẽ **hút** ánh sáng, phần không bị hút dội vào mắt thành màu ta thấy.

- **R:** phần ánh sáng dội lại, từ 0 đến 1. Mỗi lọ có 16 số R cho 16 bước sóng.
- **K:** hút mạnh đến đâu. **S:** hắt ra mạnh đến đâu.
- **Vì sao phải đổi sang K/S:** hai màu trộn vào nhau thì K cộng với K, S cộng với S. R là kết quả sau cùng nên không cộng được.

Tính bốn bước, lặp lại cho 16 bước sóng:

1. Đổi R của từng lọ ra K/S = (1 − R)² / 2R.
2. Trọng số mỗi màu = số phần × S. Hồng: 30 × 0,211 = 6,33. Vàng: 70 × 1 = 70.
3. Trộn = tổng(trọng số × K/S) / tổng trọng số = 1,60.
4. Đổi ngược ra R = 0,20.

Sau đó gom 16 số R thành ba số đỏ, lục, lam theo độ nhạy của mắt (CIE 1931), rồi đổi sang thang màn hình (sRGB), ra (245, 138, 63).

**Số 0,211** là độ sáng của hồng chia độ sáng của vàng. Đây là giả định của nhóm, chưa đo thật.

### Quy trình và task (slide 20–22)
- **Bơm lần lượt** vì chỉ có một cân. Bơm cùng lúc thì không biết mỗi màu bao nhiêu gam.
- **Khuấy sau cùng** vì rung làm cân sai.
- **Tách lõi mạng và lõi điều khiển:** nối lại mạng có thể mất vài giây. Nếu chung một luồng, bơm vẫn chạy trong lúc chờ và màu bị tràn.
- **Lệnh pha đi qua hàng đợi, lệnh Dừng dùng cờ:** lúc đang pha, máy không đọc hàng đợi, nên lệnh Dừng nằm trong đó sẽ bị trễ.
- **Mutex:** như chìa khóa phòng, ai cầm mới được sửa danh sách, xong thì trả lại.

### Bơm đúng số gam (slide 23), phần dễ bị hỏi nhất
Tắt bơm rồi màu vẫn chảy thêm. Vì vậy:

1. Còn hơn 8 g thì bơm nhanh cho đỡ lâu.
2. Còn 8 g thì bơm chậm, để phần chảy thêm nhỏ lại.
3. Còn 1,2 g thì tắt, để phần chảy thêm tự bù vào.
4. Chờ 2 giây cho màu chảy hết rồi mới cân lại.

**1,2 g từ đâu:** bơm chậm chảy 3,9 g/giây, dòng tắt dần với hằng số 0,3 giây, 3,9 × 0,3 ≈ 1,2. Số này theo mô hình giả lập, máy thật phải đo lại.

### Phát hiện lỗi (slide 24)
Suy từ cân và cảm biến mức, không cần thêm cảm biến. Bơm chạy 3 giây mà cân tăng không quá 1 g thì màu không ra, tức nghẹt ống hoặc hết màu. Cân dưới 100 g, trong khi khay rỗng đã 300 g, thì khay đã bị nhấc.

**Số cần nhớ:** khay rỗng 300 g; dự trữ 50 g mỗi chai; so cân mỗi 20 ms; khuấy 15 giây; đầy 3 cm, cạn 20 cm.

---

## TRUNG: slide 25–34

**Ý chính:** server là trung gian. Web nói chuyện với server, server nói chuyện với ESP32 và lưu lịch sử.

### REST và WebSocket (slide 25)
- **REST:** web hỏi một câu, server trả lời một câu. Hợp với bấm Pha, xem lịch sử.
- **WebSocket:** đường dây giữ mở, server tự đẩy tin lên. Hợp với số gam đổi liên tục.
- **Web không nối thẳng MQTT** vì mật khẩu MQTT sẽ nằm trong trình duyệt, ai mở trang cũng thấy.

### Một lần bấm Pha (slide 26)
Lệnh đi xuống: web → server → broker → ESP32. Trạng thái đi ngược lại. Mã mẻ đi theo suốt, nên lệnh, trạng thái và dòng lịch sử luôn khớp nhau.

### Không mất, không trùng (slide 27)
Hai việc này đi cùng nhau:

- **Không mất:** ESP32 gửi lại đến khi nhận `ack`. Server lưu xong mới gửi `ack`.
- **Không trùng:** gửi lại thì chắc chắn có lúc server nhận hai lần. Mã mẻ là khóa chính, nên lần thứ hai bị bỏ qua.

### Bảo mật (slide 28)
- **Đăng nhập:** chặn người lạ dùng web.
- **Cookie `HttpOnly`:** mã JavaScript không đọc được phiên. **`SameSite=Strict`:** trang khác không mượn phiên để gửi lệnh được.
- **ACL:** mỗi tài khoản MQTT chỉ được dùng một số topic. ESP32 chỉ nhận lệnh, nên lộ tài khoản của nó cũng không ra lệnh pha được.
- **Tham số SQL:** dữ liệu người dùng gửi lên chỉ được coi là dữ liệu, không thành câu lệnh.
- **Còn thiếu:** TLS cho MQTT. Hiện broker chỉ mở trong máy demo nên chưa bị nghe lén từ ngoài.

### Thật và giả lập (slide 29, 30)
Firmware, MQTT, server và web là chương trình thật. Chỉ phần cứng là giả lập: bơm chạy thì chương trình tự cộng gam vào cân, có cả phần chảy thêm.

- **Chứng minh được:** logic điều khiển, giao thức, xử lý lỗi.
- **Chưa chứng minh được:** sai số cân thật, màu thật, việc chia lõi trên chip thật. Con số lệch 0,2 g là trên mô phỏng, hãy nói rõ như vậy.

### Hạn chế (slide 31)
Nói thẳng ba điểm: chưa có máy thật, màu là ước lượng, giới hạn 30–300 g mới kiểm tra ở web.

**Số cần nhớ:** lệch tối đa 0,2 g; mẻ 30 đến 300 g; mẻ 100 g mất khoảng 35 giây; nghẹt ống báo sau 5,1 giây.

---

## Hỏi trúng phần không biết

Chuyển cho người phụ trách: mạng là Long, máy và màu là Tuấn Anh, server và mô phỏng là Trung. Không ai biết thì nói "phần này nhóm em chưa làm", đừng đoán.
