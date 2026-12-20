# Kịch bản thuyết trình

Tổng khoảng 8–10 phút, tính cả demo. **[→]** là bấm sang slide sau.

## Trước giờ (Trung)

1. Cắm sạc. Mở terminal, chạy `~/temp/btlon/chay-demo.sh`, để yên cửa sổ đó.
2. Mở http://localhost:8080, đăng nhập `admin` / `admin`.
3. Pha thử một mẻ 30 g, xong thì Nhấc khay, Đổ màu đi, Đặt khay lại.
4. Mở sẵn slide ở cửa sổ khác. Trung ngồi máy, bấm chuyển slide.

---

## Lượt 1: LONG (khoảng 2–3 phút)

**Bìa.** Em chào thầy và các bạn. Nhóm em xin trình bày bài tập lớn: máy pha màu IoT, bản mô phỏng. **[→]**

**Slide 1, Phân công (cả ba, mỗi người một câu).**
- **Long:** Em là Long, làm phần mạng: Wi-Fi, MQTT, xử lý mất mạng và tiết kiệm điện.
- **Tuấn Anh:** Em là Tuấn Anh, làm firmware ESP32, cảm biến, bơm và công thức màu.
- **Trung:** Em là Trung, làm server IoT, dashboard và bảo mật. **[→]**

**Slide 2, Bài toán (Long nói tiếp).** Pha màu bằng tay thì khó ra đúng một màu hai lần. Máy này pha theo số gam. Ví dụ 150 gam cam gồm 45 gam hồng và 105 gam vàng. Người dùng chọn màu trên web, máy tự bơm rồi khuấy. **[→]**

**Slide 3, Kiến trúc.** Hệ thống có bốn tầng. Perception là ESP32, Arduino Nano cùng cảm biến và bơm. Network là Wi-Fi và MQTT. Middleware là server và cơ sở dữ liệu. Application là trang web. **[→]**

**Slide 4, MQTT.** ESP32 và server trao đổi qua năm topic. Lệnh đi xuống qua cmd. Bốn topic còn lại là ESP32 gửi lên: trạng thái, kết quả, online hay offline, và nhật ký. Nếu ESP32 mất kết nối đột ngột thì broker tự báo offline thay nó, gọi là Last Will. **[→]**

**Slide 5, Mất mạng, mất điện.** Vừa bắt đầu mẻ, ESP32 ghi sẵn vào flash là "mất điện". Pha xong thì ghi đè bằng kết quả thật, rồi gửi lên đến khi server xác nhận mới xóa. Vì vậy mất mạng hay mất điện thì lịch sử vẫn còn. **[→]**

**Slide 6, Tiết kiệm điện.** Lúc rảnh, ESP32 chạy chậm lại, gửi tin thưa hơn, và cho mạch lái động cơ ngủ.
Tiếp theo bạn Tuấn Anh trình bày phần máy và firmware. **[→]**

---

## Lượt 2: TUẤN ANH (khoảng 2–3 phút)

**Slide 7, Mô hình máy.** Máy có hai loại cảm biến. Ba cảm biến siêu âm trên nắp đo mức màu trong chai, còn cân ở dưới khay đo số gam đã bơm. Ba bơm hút màu xuống khay, động cơ khuấy trộn đều. Mạch điện có hai board: Arduino Nano đọc cân và cảm biến, ESP32 lái động cơ và nối mạng. Máy không có màn hình hay nút, mọi thứ điều khiển trên web. **[→]**

**Slide 8, Từ màu ra số gam.** Mỗi điểm trên đĩa màu là một tỉ lệ ba màu. Màu cam này là 30 phần hồng, 70 phần vàng. Nhân với cỡ mẻ thì ra số gam. Còn màu hiện trên web được tính bằng công thức Kubelka-Munk, là công thức tính màu khi trộn. **[→]**

**Slide 9, Quy trình.** Máy kiểm tra còn đủ màu không, trừ khối lượng khay, bơm lần lượt từng màu, rồi khuấy 15 giây. Nếu nghẹt ống hoặc người dùng bấm Dừng thì tắt hết động cơ. **[→]**

**Slide 10, Phần mềm ESP32.** ESP32 có hai lõi. Lõi 1 điều khiển máy: nhận số đo từ Nano, bật tắt bơm. Lõi 0 lo mạng. Tách như vậy nên mạng chậm thì bơm vẫn tắt đúng lúc. **[→]**

**Slide 11, Điều khiển bơm.** ESP32 vừa bơm vừa xem số cân do Nano gửi sang. Gần đủ thì tắt sớm một chút, vì màu trong ống còn chảy thêm. Chờ 2 giây cho cân đứng yên rồi đọc số cuối.
Tiếp theo bạn Trung trình bày server và demo. **[→]**

---

## Lượt 3: TRUNG (khoảng 4 phút, có demo)

**Slide 12, Server và REST API.** Server viết bằng Go. Web gọi server qua các địa chỉ này: xem lịch sử, lưu và xóa màu, ra lệnh pha và dừng. **[→]**

**Slide 13, Một lần bấm Pha.** Người dùng bấm Pha thì web gửi lệnh lên server bằng REST. Server chuyển xuống ESP32 bằng MQTT. ESP32 vừa bơm vừa gửi số gam về, server đẩy ngay lên web bằng WebSocket. Pha xong thì server lưu kết quả vào SQLite. **[→]**

**Slide 14, Bảo mật.** Muốn vào web phải đăng nhập. Muốn vào MQTT phải có tài khoản. ESP32 chỉ được nhận lệnh, nên lộ tài khoản của nó thì cũng không gửi lệnh pha được. Web trên Internet chạy qua HTTPS. **[→]**

**Slide 15, Dashboard.** Người dùng chỉ làm ba bước: chọn màu, chọn cỡ, bấm Pha. Em xin demo luôn ạ.

### Demo (chuyển sang trình duyệt)

| Làm | Nói |
|---|---|
| Chọn Cam, 100 g, bấm **Pha** | Em pha 100 gam màu cam. |
| Chỉ khung **MQTT gửi đi** | Đây là lệnh server vừa gửi xuống ESP32. |
| Chỉ khung **ESP32 console** | ESP32 nhận lệnh, trừ bì, rồi bật bơm hồng. |
| Chỉ khung **MQTT nhận về** | Số gam ESP32 gửi về liên tục. |
| Chỉ dòng **Mức màu** | Cảm biến siêu âm thấy mức hồng và vàng tụt xuống. |
| Đợi **Hoàn thành**, kéo xuống Lịch sử | Pha xong, kết quả đã được lưu lại. |

**Còn thời gian thì pha thêm mẻ nữa:** bấm Nhấc khay, Đổ màu đi, Đặt khay lại, rồi Pha 30 g. Nói: "Máy tự đọc cân nên biết khay đã trống, lúc đó mới cho pha tiếp."

Quay lại slide, bấm sang trang cuối: **Phần trình bày của nhóm em đến đây là hết. Em cảm ơn thầy và các bạn đã lắng nghe.**

---

## Chỉ dùng khi bị hỏi

- **Máy thật đâu?** Đây là bản mô phỏng: firmware viết cho ESP32 được biên dịch để chạy trên máy tính, phần cứng là giả lập. *(Tuấn Anh)*
- **Kết quả quan trọng sao dùng QoS 0?** Vì ESP32 tự gửi lại đến khi server xác nhận đã lưu. *(Long)*
- **MQTT có mã hóa không?** Chưa. Broker chỉ mở trong máy chạy demo. ESP32 đặt ở nơi khác thì phải bật TLS. *(Trung)*
- **Màu trên web có đúng màu thật không?** Gần đúng thôi. Số liệu ba màu là ước lượng, muốn chuẩn phải pha thử rồi đo lại. *(Tuấn Anh)*
- **Có pha được mọi màu RGB không?** Không, chỉ những màu trộn được từ ba lọ này. *(Tuấn Anh)*
