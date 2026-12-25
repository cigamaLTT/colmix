# Kịch bản thuyết trình

33 slide, khoảng 17 phút kể cả demo. **[→]** là bấm sang slide sau.

**Nếu chỉ có 10 phút:** lướt nhanh các slide 6, 9, 15, 17, 21, 26, 28 (chỉ đọc tiêu đề). Thầy hỏi tới thì mở lại.

## Trước giờ (Trung)

1. Cắm sạc. Mở terminal, chạy `~/temp/btlon/chay-demo.sh`, để yên cửa sổ đó.
2. Mở http://localhost:8080, đăng nhập `admin` / `admin`.
3. Pha thử một mẻ 30 g, xong thì Nhấc khay, Đổ màu đi, Đặt khay lại.
4. Mở sẵn slide ở cửa sổ khác. Trung ngồi máy, bấm chuyển slide.

---

## Lượt 1: LONG (slide 1–9)

**Bìa.** Em chào thầy và các bạn. Nhóm em xin trình bày bài tập lớn: máy pha màu IoT, bản mô phỏng. **[→]**

**1. Phân công (mỗi người một câu).**
- **Long:** Em là Long, làm phần mạng: Wi-Fi, MQTT, xử lý mất mạng và tiết kiệm điện.
- **Tuấn Anh:** Em là Tuấn Anh, làm firmware ESP32, cảm biến, bơm và công thức màu.
- **Trung:** Em là Trung, làm server IoT, dashboard và bảo mật. **[→]**

**2. Bài toán.** Pha màu bằng tay thì khó ra đúng một màu hai lần. Máy này pha theo số gam. Ví dụ 150 gam cam gồm 45 gam hồng và 105 gam vàng. Người dùng chọn màu trên web, máy tự bơm rồi khuấy. **[→]**

**3. Kiến trúc.** Hệ thống có bốn tầng: thiết bị, mạng, server và web. Điểm chính là ESP32 tự quyết định bật tắt bơm, server chỉ gửi tỉ lệ và khối lượng. Nhờ có broker ở giữa nên ESP32 và server không cần ở cùng mạng. **[→]**

**4. MQTT hoạt động thế nào.** Hai bên không gửi thẳng cho nhau. Bên gửi publish lên một topic, bên nào đã subscribe thì broker chuyển tới. Nếu dùng HTTP thì ESP32 phải hỏi liên tục mới biết có lệnh. **[→]**

**5. Topic và QoS.** Lệnh dùng QoS 1 vì không được mất lệnh Dừng. QoS 1 có thể gửi trùng, nên ESP32 so mã lệnh để bỏ lệnh trùng. Trạng thái dùng QoS 0 vì khi pha, nửa giây sau đã có tin mới. **[→]**

**6. Bên trong một tin.** Tin là JSON. Lệnh có mã mẻ, tỉ lệ ba màu và tổng số gam. Trạng thái có bước đang chạy, số gam đã bơm và mức màu còn lại. **[→]**

**7. Mất mạng.** Đang pha mà mất mạng thì máy vẫn pha xong. Broker báo offline thay cho ESP32, gọi là Last Will. Lệnh gửi lúc máy offline thì bị bỏ, để có mạng lại máy không tự nhiên bơm. **[→]**

**8. Mất điện.** Lúc mất điện thì chương trình không kịp làm gì. Vì vậy vừa bắt đầu mẻ, ESP32 ghi sẵn vào flash là "mất điện". Pha xong thì ghi đè bằng kết quả thật, rồi gửi đến khi server xác nhận mới xóa. **[→]**

**9. Tiết kiệm điện.** Lúc rảnh, ESP32 giảm xung nhịp, đo và gửi thưa hơn. Nhóm em không dùng deep sleep vì khi đó Wi-Fi tắt, máy không nhận được lệnh.
Tiếp theo bạn Tuấn Anh trình bày phần máy và firmware. **[→]**

---

## Lượt 2: TUẤN ANH (slide 10–23)

**10. Mô hình máy.** Ba cảm biến siêu âm trên nắp đo mức màu trong chai. Cân dưới khay đo số gam đã bơm. Ba bơm hút màu xuống khay, động cơ khuấy trộn đều. **[→]**

**11. Cân.** Load cell bị đè thì cong đi một chút và tạo ra điện áp rất nhỏ. HX711 khuếch đại rồi đổi thành số 24 bit. ESP32 đọc từng bit, chia cho hệ số hiệu chuẩn thì ra gam. **[→]**

**12. Mức màu.** Cảm biến phát sóng siêu âm xuống mặt màu và đo thời gian dội về, từ đó ra khoảng cách. Cách 3 cm là đầy, 20 cm là cạn. Máy luôn chừa 50 gam để ống không hút phải không khí. **[→]**

**13. Từ màu ra số gam.** Mỗi điểm trên đĩa màu là một tỉ lệ ba màu. Nhân với cỡ mẻ thì ra số gam. Đĩa chỉ có những màu máy pha được. **[→]**

**14. Màu nào thì phản xạ ánh sáng nấy.** Độ phản xạ R là phần ánh sáng dội lại mắt. Đường màu vàng: ánh sáng tím chỉ dội 5%, ánh sáng đỏ dội 89%, nên mắt thấy màu vàng. **[→]**

**15. Trộn ở một bước sóng.** Ví dụ trộn 30 hồng với 70 vàng, xét ánh sáng 500 nm. R không cộng được khi trộn, nên em đổi sang K/S là hấp thụ trên tán xạ. Trộn theo lượng từng màu ra 1,60, rồi đổi ngược lại được R của màu cam là 0,20. **[→]**

**16. Đủ 16 bước sóng.** Làm như vậy cho 16 bước sóng thì được đường màu cam. Vùng lam và lục bị hút nhiều, vùng đỏ dội hơn 80%, nên mắt thấy màu cam. **[→]**

**17. Ra mã RGB.** Mỗi bước sóng góp vào ba kênh đỏ, lục, lam theo chuẩn CIE 1931. Cộng lại rồi đổi sang thang sRGB thì ra 245, 138, 63. **[→]**

**18. Đổi tỉ lệ.** Đây là màu tính được khi trộn từng cặp. Dải cuối chỉ lấy trung bình RGB nên nhạt, kém rực hơn. Các màu này là ước lượng, còn số gam bơm thì không phụ thuộc vào đây. **[→]**

**19. Quy trình.** Máy kiểm tra mức màu, trừ bì, bơm lần lượt từng màu rồi khuấy. Phải bơm lần lượt vì chỉ có một cân. **[→]**

**20. Phần mềm ESP32.** Lõi 1 điều khiển máy, lõi 0 lo mạng. Nối lại MQTT có thể mất vài giây, tách ra thì bơm vẫn tắt đúng lúc. **[→]**

**21. Trao đổi giữa các task.** Lệnh pha đi qua hàng đợi. Lệnh Dừng dùng cờ riêng để có tác dụng ngay. Dữ liệu nhiều task cùng sửa thì có mutex bảo vệ. **[→]**

**22. Bơm đúng số gam.** Đây là phần quan trọng nhất. ESP32 vừa bơm vừa cân. Còn 8 gam thì bơm chậm lại, còn 1,2 gam thì tắt, vì màu còn chảy thêm. Trên đồ thị, ba đoạn dốc là lúc bơm ba màu, đoạn ngang là lúc chờ cân. **[→]**

**23. Phát hiện lỗi.** Máy nhận ra lỗi bằng chính cân và cảm biến mức. Ví dụ bơm 3 giây mà cân không tăng thì là nghẹt ống hoặc hết màu.
Tiếp theo bạn Trung trình bày server và demo. **[→]**

---

## Lượt 3: TRUNG (slide 24–33, có demo)

**24. Server.** Server viết bằng Go. Ra lệnh và xem lịch sử thì dùng REST. Số gam thay đổi liên tục thì dùng WebSocket để server tự đẩy lên. **[→]**

**25. Một lần bấm Pha.** Lệnh đi từ web qua server, broker rồi tới ESP32. ESP32 vừa pha vừa gửi trạng thái ngược về. Pha xong, server lưu kết quả rồi gửi ack, lúc đó ESP32 mới xóa bản ghi. **[→]**

**26. Lưu kết quả.** Mã mẻ là khóa chính, nên ESP32 gửi lại nhiều lần vẫn chỉ có một dòng. **[→]**

**27. Bảo mật.** Muốn vào web phải đăng nhập, muốn vào broker phải có tài khoản. ESP32 chỉ được nhận lệnh, nên lộ tài khoản của nó cũng không gửi lệnh pha được. Phần còn thiếu là TLS cho MQTT. **[→]**

**28. Thật và giả lập.** Firmware, MQTT, server và web chạy thật. Cân, cảm biến, bơm là giả lập. **[→]**

**29. Kết quả.** Các mẻ thử lệch tối đa 0,2 gam mỗi màu. Đây là số trên mô phỏng, máy thật sẽ lệch nhiều hơn. **[→]**

**30. Hạn chế.** Việc cần làm đầu tiên là dựng máy thật và hiệu chuẩn cân. **[→]**

**31. Dashboard, chọn màu.** Người dùng làm ba bước: chọn màu, chọn cỡ, bấm Pha. **[→]**

**32. Dashboard, đang pha.** Bên phải là tiến độ, bên dưới là nhật ký ESP32 và tin MQTT hai chiều. Em xin demo luôn ạ. **[→]**

### 33. Demo (slide trống, chuyển sang trình duyệt)

| Làm | Nói |
|---|---|
| Chọn Cam, 100 g, bấm **Pha** | Em pha 100 gam màu cam. |
| Chỉ khung **MQTT gửi đi** | Đây là lệnh server vừa gửi xuống ESP32. |
| Chỉ khung **ESP32 console** | ESP32 nhận lệnh, trừ bì, rồi bật bơm hồng. |
| Chỉ khung **MQTT nhận về** | Số gam ESP32 gửi về liên tục. |
| Chỉ dòng **Mức màu** | Cảm biến siêu âm thấy mức hồng và vàng tụt xuống. |
| Đợi **Hoàn thành**, kéo xuống Lịch sử | Pha xong, kết quả đã được lưu lại. |

**Còn thời gian thì pha thêm mẻ nữa:** bấm Nhấc khay, Đổ màu đi, Đặt khay lại, rồi Pha 30 g. Nói: "Máy tự đọc cân nên biết khay đã trống, lúc đó mới cho pha tiếp."

**Demo hỏng thì** quay lại slide 31, 32 và nói theo ảnh.

Bấm sang trang cuối: **Phần trình bày của nhóm em đến đây là hết. Em cảm ơn thầy và các bạn đã lắng nghe.**

---

## Câu thầy có thể hỏi

### Mạng (Long)

| Câu hỏi | Trả lời ngắn | Slide |
|---|---|---|
| Sao dùng MQTT mà không dùng HTTP? | HTTP thì ESP32 phải hỏi liên tục. MQTT đẩy lệnh tới ngay, có sẵn QoS và Last Will. | 4 |
| Kết quả quan trọng sao dùng QoS 0? | Thư viện PubSubClient chỉ gửi được QoS 0. ESP32 tự gửi lại đến khi server báo đã lưu, chắc hơn QoS 1 vì QoS 1 chỉ báo tới broker. | 5, 26 |
| QoS 1 gửi trùng thì có pha hai lần không? | Không. ESP32 so mã lệnh với mẻ gần nhất. | 5 |
| Mất mạng lúc đang bơm thì sao? | Pha tiếp đến xong, vì ESP32 tự điều khiển. | 7 |
| Sao web biết máy offline? | Broker gửi Last Will. Kết nối treo thì chờ tối đa khoảng 22 giây. | 7 |
| Mất điện rồi có điện lại thì sao? | Không tự bơm tiếp. Lịch sử ghi "Mất điện giữa mẻ". | 8 |
| Sao không dùng deep sleep? | Wi-Fi tắt thì không nhận được lệnh. | 9 |

### Thiết bị (Tuấn Anh)

| Câu hỏi | Trả lời ngắn | Slide |
|---|---|---|
| Sao phải có HX711? | Điện áp load cell quá nhỏ, ESP32 không đọc trực tiếp được. | 11 |
| Sao không bơm theo thời gian? | Lưu lượng đổi theo độ đặc, độ mòn ống, mức màu. Cân thì luôn đúng số gam. | 22 |
| Con số 1,2 g ở đâu ra? | PWM 100 cho khoảng 3,9 g/giây, dòng tắt dần với hằng số 0,3 giây: 3,9 × 0,3 ≈ 1,2 g. Đây là theo mô hình giả lập, máy thật phải đo lại. | 22 |
| Sao không dùng PID? | Bơm chỉ thêm màu, không rút lại được, nên quan trọng là không vượt. Hai tốc độ và tắt sớm là đủ, lệch tối đa 0,2 g trên mô phỏng. | 22, 29 |
| Sao không bơm ba màu cùng lúc? | Chỉ có một cân, không biết mỗi màu được bao nhiêu gam. | 19 |
| Sao cần FreeRTOS, sao chia hai lõi? | Để mạng chậm không làm bơm tắt trễ. | 20 |
| Hai task cùng sửa một biến thì sao? | Lệnh đi qua hàng đợi, danh sách có mutex. Số cân chỉ do sensorTask ghi, task khác chỉ đọc. | 21 |
| R, K, S là gì? | R là phần ánh sáng dội lại. K là độ hấp thụ, S là độ tán xạ của màu vẽ. | 14, 15 |
| Sao không lấy trung bình RGB? | RGB tả ánh sáng phát ra, còn màu vẽ hút ánh sáng. Lấy trung bình thì màu nhạt, kém rực. | 18 |
| Có màu thật thì đo thế nào? | Quét mẫu, để khô, đo R bằng máy đo quang phổ, rồi pha thử vài tỉ lệ đã cân để chỉnh hệ số tán xạ. | 18 |
| Có pha được mọi màu RGB không? | Không, chỉ những màu trộn được từ ba lọ này. | 13 |
| Màu trên web có đúng màu thật không? | Gần đúng. Số liệu ba màu là ước lượng, muốn chuẩn phải pha thử rồi đo. | 18 |

### Server, bảo mật, mô phỏng (Trung)

| Câu hỏi | Trả lời ngắn | Slide |
|---|---|---|
| Đã có REST sao còn WebSocket? | REST thì web phải hỏi liên tục. WebSocket để server tự đẩy số gam lên. | 24 |
| Sao web không nối thẳng MQTT? | Tài khoản MQTT sẽ lộ ra trình duyệt, và cần server để lưu lịch sử. | 3 |
| Gửi lại kết quả có bị ghi trùng không? | Không. Mã mẻ là khóa chính, trùng thì bỏ qua. | 26 |
| MQTT có mã hóa không? | Chưa. Broker chỉ mở trong máy demo. ESP32 đặt nơi khác thì phải bật TLS. | 27 |
| Lộ tài khoản ESP32 thì sao? | Không gửi lệnh pha được, nhưng vẫn gửi được trạng thái giả. | 27 |
| Gọi thẳng API pha 5000 g thì sao? | Server chưa chặn. ESP32 báo thiếu màu nên không bơm. Đây là điểm cần sửa. | 30 |
| Máy thật đâu? Mô phỏng thì chứng minh được gì? | Chứng minh logic điều khiển, giao thức và xử lý lỗi. Chưa chứng minh được sai số cân thật và việc chia lõi trên chip thật. | 28 |
