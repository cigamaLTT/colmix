# Lời nói theo slide

Khoảng 8–10 phút, tính cả demo. Không cần đọc nguyên văn, nắm ý là được.

## Trước giờ thuyết trình

1. `cd ~/temp/btlon/simulation/server && go run .`, mở http://localhost:8080.
2. Mở project Wokwi, bấm chạy (biên dịch miễn phí có khi phải xếp hàng, nút play còn đó là chưa chạy, bấm lại), đợi web hiện **Trực tuyến** rồi mới bấm Pha. Lệnh gửi trước lúc đó sẽ bị bỏ.
3. Để tab Wokwi và tab web ở **hai cửa sổ cạnh nhau**. Tab Wokwi bị che thì mô phỏng chạy rất chậm.
4. Pha thử một mẻ. Quay video màn hình để dự phòng khi phòng học không có mạng.
5. Khi demo chọn cỡ **30 g** cho nhanh.
6. Dùng đúng `sketch.ino` mới nhất. LCD phải ghi `T0 D0 L0 g`, ghi C, M, Y là đang chạy bản cũ.
7. Broker HiveMQ công cộng có lúc chậm, web chưa hiện Trực tuyến thì đợi thêm nửa phút.

**Cách demo không cần Wokwi, không cần mạng:** `cd ~/temp/btlon/simulation/may-ao && ./chay.sh`, mở http://localhost:8080. Tắt server đang chạy trước vì trùng cổng 8080. Lỗi thử bằng cách gõ vào terminal: `nghet 1` rồi `nghet 0`, `cay 19` rồi `cay 5`. Nói rõ với thầy cô: đây là firmware thật được biên dịch chạy trên máy tính, còn phần cứng là giả lập.

## Từng slide

**Bìa.** Em xin trình bày bài tập lớn: máy pha màu IoT, bản mô phỏng.

**1. Bài toán.** Pha tay khó ra đúng một màu hai lần, vì tỉ lệ mỗi lần một khác. Máy này pha theo số gam. Máy dùng ba màu gouache: xanh trời, màu da và xanh cây. Ví dụ 150 g xanh lá gồm 45 g màu da và 105 g xanh cây. Người dùng chọn màu trên web.

**2. Kiến trúc.** Hệ thống có bốn tầng: Perception là phần cứng đo và điều khiển, Network là đường truyền tin, Middleware là server xử lý và lưu dữ liệu, Application là web cho người dùng. ESP32 đọc cảm biến và điều khiển bơm. Nó dùng Wi-Fi để vào mạng, rồi trao đổi với server qua MQTT. Server viết bằng Go, lưu dữ liệu vào SQLite và đẩy trạng thái lên web.

**3. Mạch mô phỏng.** Ba cảm biến siêu âm đo mức màu trong ba ngăn. HX711 đọc cân. Bốn đèn LED thay cho ba bơm và động cơ khuấy. Wokwi không có bơm thật nên lượng màu chảy ra do firmware giả lập.

**4. Quy trình.** Máy kiểm tra đủ màu, trừ khối lượng khay, bơm từng màu, rồi khuấy. Có lỗi hoặc bấm Dừng thì tắt hết động cơ.

**5. Bơm đúng số gam.** Tắt bơm rồi màu vẫn chảy thêm. Nếu đợi đủ 45 g mới tắt thì ra 47,5 g. Máy bơm chậm lại khi còn 8 g và ngắt sớm 1,2 g, nên ra 44,8 g. Đây là số tính từ mô hình bơm.

**6. Phần mềm ESP32.** Chia thành ba task và `loop()`. Task điều khiển có ưu tiên cao nhất, task mạng chạy ở lõi khác. Mạng có chậm thì bơm vẫn tắt đúng lúc.

**7. MQTT.** Có bốn topic: lệnh, trạng thái, kết quả, và online/offline. Trạng thái gửi liên tục nên mất một tin không sao, dùng QoS 0. Kết quả thì phải chắc chắn tới, nên ESP32 gửi lại đến khi server xác nhận.

**8. Mất mạng, mất điện.** Khi bắt đầu mẻ, máy ghi sẵn vào flash là "mất điện". Pha xong thì ghi đè kết quả thật. Nếu mất điện thật, bản ghi đó còn lại và được gửi đi khi có điện.

**9. Tiết kiệm điện.** Lúc rảnh, CPU giảm còn 80 MHz, đo và gửi thưa hơn. Lượng dữ liệu gửi giảm từ 280 xuống 23 byte mỗi giây.

**10. Dashboard.** Người dùng làm ba bước như máy pha sơn ngoài tiệm: chọn màu, chọn cỡ, bấm pha. Bảng màu gồm mọi màu pha được từ ba lọ này: sang trái là xanh dương, sang phải là xanh lá, lên trên thì nhạt dần vì thêm màu da. Hai dải bên dưới để chỉnh từng chút, lỡ tay thì bấm Hoàn tác. Cỡ bấm nhanh hoặc tự nhập từ 30 đến 300 g. Máy tự tính số gam từng màu. Nền xám để mắt không nhìn sai màu. Đang pha thì bảng này đổi thành tiến độ và nút Dừng. Máy 3D bên trái chạy theo dữ liệu ESP32 gửi lên: bơm nào đang chạy thì quay, màu chảy qua ống xuống khay. Phía dưới là biểu đồ và lịch sử, bấm vào mẻ cũ để chọn lại đúng màu đó.

**11. Demo.** Làm theo bảng. Thiếu thời gian thì chỉ làm bước 1, 2 và 4.

**12. Kiểm thử.** Các mẻ và tình huống lỗi chạy trên máy tính với chính firmware này và phần cứng giả lập. Sai số khoảng 0,2 g là của mô hình, máy thật phải đo lại.

**13. Giới hạn.** Bản này là mô phỏng. Làm máy thật thì thay LED bằng bơm qua DRV8833, hiệu chuẩn cân, và dùng broker riêng có mật khẩu.

## Câu hỏi có thể gặp

**Sao dùng MQTT mà không dùng HTTP?** ESP32 cần nhận lệnh bất cứ lúc nào. Với HTTP nó phải hỏi server liên tục. MQTT giữ sẵn kết nối, tin nhỏ, và có Last Will để biết thiết bị mất kết nối.

**MQTT khác Wi-Fi thế nào?** Wi-Fi là đường truyền. MQTT là cách trao đổi tin nhắn chạy trên đường truyền đó, qua TCP.

**Sao `/result` không dùng QoS 1?** Thư viện PubSubClient chỉ gửi được QoS 0. Mà QoS 1 cũng chỉ xác nhận tới broker, còn ở đây cần biết server đã ghi database, nên server tự gửi tin xác nhận.

**Gửi lại nhiều lần có bị trùng lịch sử không?** Không. Mỗi mẻ có `commandId` riêng, server chỉ lưu một bản cho mỗi mã.

**Sao cần FreeRTOS?** Để điều khiển bơm không phải chờ mạng. Viết chung trong `loop()` thì lúc kết nối lại mạng, bơm có thể tắt trễ.

**Sao đo bằng cân mà không đếm thời gian bơm?** Tốc độ bơm thay đổi theo nguồn điện, độ đặc của màu và độ đầy của ngăn. Cân đo trực tiếp lượng màu đã ra.

**Có an toàn không?** Bản mô phỏng thì chưa: broker công cộng, ai biết topic cũng gửi lệnh được. Server đã hỗ trợ kết nối TLS và mật khẩu web, firmware còn phải đổi sang `WiFiClientSecure`.

**Màu pha ra có đúng màu trên web không?** Web chỉ ước lượng. Muốn chính xác phải thử với màu thật hoặc thêm cảm biến màu.

**Chọn màu trên bảng màu thì máy tính tỉ lệ thế nào?** Chiều dọc là phần trăm màu da. Phần còn lại chia cho xanh trời và xanh cây theo chiều ngang. Sau đó làm tròn từng phần trăm, phần dưới 2% bỏ đi.

**Màu trên web tính bằng gì?** Bằng lý thuyết Kubelka-Munk cho màu đục: mỗi màu vừa hút vừa tán xạ ánh sáng, tính riêng ở 16 bước sóng rồi đổi ra màu màn hình. Màu ba lọ lấy từ ảnh sản phẩm vì hãng không công bố số đo. Đường phản xạ dựng lại theo Burns 2017 (arXiv:1710.06364). Độ tán xạ là giả định, muốn chính xác phải pha thử rồi chỉnh.

**Sao không pha được đỏ, cam, vàng, tím?** Máy pha được những màu nằm giữa ba màu gốc. Ba lọ này cho dải xanh dương, xanh lá đến màu da. Muốn dải rộng hơn thì thay ba lọ khác, phần cứng và quy trình giữ nguyên, chỉ đổi số liệu màu.

**Số liệu có phải giả không?** Tỉ lệ và số gam cần bơm là tính thật. Số gam đã bơm là do firmware giả lập, vì Wokwi không có bơm. Màu của ba lọ lấy từ ảnh sản phẩm, chưa đo từ màu thật.

**Sao giao diện chỉ có ba bước?** Em tham khảo phần mềm máy pha sơn Corob và Datacolor: người bán chọn màu, sản phẩm nền và cỡ lon rồi bấm pha, phần mềm tự tính lượng từng màu. Máy này không có sơn nền nên còn màu và cỡ.
