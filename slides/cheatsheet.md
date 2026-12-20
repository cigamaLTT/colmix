# Tóm tắt để ôn trước khi lên

Lời nói và câu hỏi dự kiến nằm ở `kich-ban.md`. File này ghi ý phải nắm và số phải nhớ của từng người. Lý do đầy đủ của từng quyết định: `../bao-cao/giai-thich-thiet-ke.md`.

**Cả ba phải nắm:** Arduino Nano đọc cân và cảm biến, gửi số sang ESP32. ESP32 tự bật tắt bơm theo số cân. Server chỉ gửi tỉ lệ và khối lượng. Vì vậy mất mạng máy vẫn pha nốt đúng số gam và vẫn tự dừng khi có lỗi, nhưng không bắt đầu được mẻ mới vì máy không có nút.

**Cả ba phải nói đúng về hiện trạng:** firmware, server, web chạy đầy đủ trên máy ảo. Firmware biên dịch được cho ESP32 và Nano nhưng chưa nạp. Mạch mới có sơ đồ, chưa lắp. Mọi số gam là số trên mô phỏng.

## Long: slide 1–4 và 15–20

- **Hai mức bảo đảm tin:** QoS 0 gửi một lần, có thể mất. QoS 1 chắc chắn tới broker nhưng có thể trùng. Lệnh dùng QoS 1, máy so mã mẻ để bỏ lệnh trùng.
- **Kết quả mẻ** dùng QoS 0 nhưng máy tự gửi lại mỗi 3 giây đến khi server báo đã lưu vào cơ sở dữ liệu.
- **Last Will:** lúc kết nối, máy gửi sẵn cho broker lời báo "offline". Máy mất kết nối thì broker phát lời đó thay.
- **TLS:** máy kiểm tra chứng chỉ server trước, đúng rồi mới gửi khóa. Server tự lập nơi cấp chứng chỉ (CA), chứng chỉ gốc đi kèm mã cài đặt.
- **Mất điện:** ghi sẵn bản ghi "mất điện" lúc bắt đầu mẻ, pha xong mới thay bằng kết quả thật.

**Số cần nhớ:** 7 loại tin; phát hiện mất mạng tối đa khoảng 22 giây (15 × 1,5); cảnh báo sau 90 giây; flash giữ 40 mẻ; xung nhịp 240 xuống 80 MHz.

## Tuấn Anh: slide 5–14

- **Cân:** gam = (số đọc − mốc 0) / số đọc cho mỗi gam. Hai hệ số này đo riêng từng máy khi hiệu chuẩn.
- **Nano và ESP32:** một dây UART, 10 dòng mỗi giây, mỗi dòng có mã kiểm tra. Quá 0,5 giây không có dòng đúng thì tắt bơm.
- **Mức màu** chỉ để biết còn đủ màu không. Số gam bơm do cân quyết định.
- **Bơm:** còn hơn 8 g thì nhanh, dưới 8 g thì chậm, còn khoảng 1,2 g thì tắt, chờ 2 giây rồi ghi số.
- **Tự chỉnh:** sau mỗi mẻ, điểm tắt dịch nửa đường tới lượng chảy thêm vừa đo. Chỉ học khi bơm từ 15 g trở lên.
- **Hai lõi:** nối lại mạng có thể mất vài giây, tách sang lõi 0 thì bơm vẫn tắt đúng lúc.
- **Kubelka–Munk:** màu vẽ hút ánh sáng nên không lấy trung bình RGB được. Đổi sang K/S thì cộng được theo lượng màu. Chỉ dùng để hiển thị.

**Số cần nhớ:** so cân mỗi 20 ms; nghẹt ống sau 3 giây cân tăng không quá 1 g; dự trữ 50 g mỗi chai; điểm tắt trong khoảng 0,3–3 g; khuấy 15 giây.

## Trung: slide 21–30

- **REST** cho hành động như Pha, Dừng. **WebSocket** cho số gam đổi liên tục, server tự đẩy lên.
- **Không mất:** server lưu xong mới xác nhận, chưa xác nhận thì máy gửi lại.
- **Không trùng:** khóa chính là cặp mã máy và mã mẻ, gửi lại thì server bỏ qua.
- **Phân quyền** kiểm tra ở server, không dựa vào việc ẩn nút trên web.
- **Máy ảo** biên dịch từ đúng file `sketch.ino`, chỉ Nano, cân và bơm là giả lập. Chứng minh được logic, giao thức, xử lý lỗi. Chưa chứng minh được sai số cân thật.

**Số cần nhớ:** 50 bài test; 18 mẻ, lệch lớn nhất 0,44 g; mẻ Cam 100 g mất khoảng 33 giây; 20 máy ảo, 274 lệnh, 274 mẻ; sai mật khẩu 5 lần thì chờ 15 phút; sao lưu mỗi ngày, giữ 14 bản.
