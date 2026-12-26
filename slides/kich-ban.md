# Kịch bản thuyết trình COLMIX

30 slide chính và 5 slide phụ lục, khoảng 20 phút kể cả demo. **[→]** là bấm sang slide sau.

| Lượt | Người | Slide | Thời gian |
|---|---|---|---|
| 1 | Long | 1–4: bài toán, kiến trúc | 2 phút |
| 2 | Tuấn Anh | 5–14: máy và firmware | 5 phút 30 |
| 3 | Long | 15–20: mạng và độ tin cậy | 3 phút |
| 4 | Trung | 21–29: server, giao diện, kiểm thử | 4 phút 30 |
| 5 | Trung | 30: demo | 3 phút 30 |

**Nếu chỉ có 15 phút:** bỏ qua các slide 3, 8, 12, 14, 19, 20, 21, 23, 24 và chỉ demo một mẻ 30 g.

## Chuẩn bị (Trung, trước giờ ít nhất 15 phút)

1. Cắm sạc. Trong thư mục dự án chạy `docker compose up`. Lần đầu cần Internet để tạo image, nên phải chạy thử từ hôm trước.
2. Mở http://localhost:8080, đăng nhập `admin` bằng mật khẩu in trên terminal, đổi mật khẩu ngay.
3. Kiểm tra cả ba máy ảo hiện "Trực tuyến". Pha thử 30 g trên Máy ảo 1, rồi Nhấc khay, Đổ màu đi, Đặt khay lại.
4. Mở terminal thứ hai ở cùng thư mục, gõ sẵn lệnh gây nghẹt ống nhưng chưa Enter:
   `docker compose exec may-2 may-ao nghet 1`
5. Trung ngồi máy và bấm chuyển slide.

---

## Lượt 1: LONG (slide 1–4)

**Bìa.** Em chào thầy cô và các bạn. Nhóm em là TankSchordinger, hôm nay trình bày đề tài COLMIX, một hệ thống máy pha màu điều khiển qua mạng. **[→]**

**1. Nhóm thực hiện.** Nhóm có ba người. Em là Long, phụ trách phần mạng. Bạn Tuấn Anh làm firmware, cảm biến và điều khiển bơm. Bạn Trung làm server, giao diện web và kiểm thử. **[→]**

**2. Bài toán.** Khi pha màu bằng tay, người pha ước lượng bằng mắt, nên lần sau rất khó ra lại đúng màu lần trước. COLMIX chuyển việc đó thành cân. Một màu được lưu thành tỉ lệ của ba màu gốc: xanh lơ, hồng và vàng. Ví dụ màu cam trên slide là 30 phần hồng, 70 phần vàng. Muốn 150 gam thì máy bơm 45 gam hồng và 105 gam vàng rồi khuấy đều. **[→]**

**3. Phạm vi và yêu cầu.** Người dùng chọn màu, chọn khối lượng từ 30 đến 300 gam, rồi theo dõi mẻ pha trên web. Một server quản lý được nhiều máy ở nhiều nơi. Về phía máy có ba yêu cầu: bơm đúng khối lượng, tự dừng khi gặp sự cố kể cả lúc mất mạng, và không làm mất kết quả của mẻ nào. Các phần sau đều xoay quanh ba yêu cầu này. Hiện hệ thống chạy trên máy ảo, phần cứng hoàn chỉnh chưa lắp xong. **[→]**

**4. Kiến trúc.** Bên trái là trình duyệt, ở giữa là server, bên phải là các máy pha, mỗi máy có một ESP32. Server và máy trao đổi qua MQTT có mã hóa. Server chỉ gửi xuống tỉ lệ và khối lượng, còn bật tắt bơm lúc nào là do ESP32 trong máy quyết định dựa trên số cân. Vì vậy mạng chậm cũng không làm bơm quá tay. Tiếp theo bạn Tuấn Anh sẽ đi vào bên trong máy. **[→]**

---

## Lượt 2: TUẤN ANH (slide 5–14)

**5. Cấu tạo máy.** Đây là mô hình 3D của máy. Ba chai màu nằm trong hộp, mỗi chai có một bơm nhu động và một cảm biến siêu âm ở trên nắp. Màu chảy xuống khay phía trước. Dưới khay là cân, trên khay là động cơ khuấy. Bên hông là mạch điện, gồm ESP32, Arduino Nano và mạch lái động cơ. Máy không có màn hình hay nút, mọi thao tác làm trên web. **[→]**

**6. Kết nối phần cứng.** Máy có hai board. Arduino Nano chỉ đọc cảm biến: ba cảm biến mức và cân. Nó gửi số đo sang ESP32 mười lần mỗi giây qua một dây UART. ESP32 dùng số đó để điều khiển bơm và khuấy, đồng thời lo phần mạng. Nhóm chia như vậy vì cảm biến chạy 5 vôn, nối thẳng vào Nano được, còn chân ESP32 chỉ chịu khoảng 3,6 vôn. Chân ESP32 cũng không đủ dòng cho động cơ nên phải qua mạch DRV8833, dùng nguồn 9 vôn riêng. Sơ đồ mạch đã vẽ xong, chưa lắp. **[→]**

**7. Đo khối lượng.** Khi có vật đè lên, load cell cong đi một chút và sinh ra điện áp rất nhỏ. HX711 khuếch đại điện áp đó và đổi thành số 24 bit, Nano chuyển nguyên số đó sang ESP32. Để đổi sang gam cần hai số: số đọc khi cân trống và số đọc tăng thêm cho mỗi gam. Mỗi máy lắp ra một khác, nên hai số này đo riêng cho từng máy, theo ba bước trên slide, rồi lưu vào bộ nhớ flash. Máy thật chưa hiệu chuẩn xong thì từ chối bơm. **[→]**

**8. Đo mức màu.** Cảm biến phát sóng siêu âm xuống mặt màu rồi đo thời gian dội về. Cách 3 xăng-ti-mét là chai đầy, cách 20 là cạn. Số đo này dùng để kiểm tra trước khi pha: chai phải còn đủ lượng cần dùng cộng 50 gam dự trữ, để ống không hút phải không khí. Nếu ba lần liền không có sóng dội về, máy kết luận cảm biến bị hỏng. **[→]**

**9. Quy trình một mẻ.** Máy kiểm tra mức màu, trừ khối lượng khay, bơm lần lượt từng màu, cuối cùng khuấy 15 giây. Phải bơm lần lượt vì cả máy chỉ có một cân. Khuấy để sau cùng vì rung làm số cân dao động. Mọi trường hợp dừng giữa chừng đều đi qua một chỗ chung là tắt hết động cơ. **[→]**

**10. Điều khiển bơm.** Đây là số cân thực tế của một mẻ màu nâu 100 gam chạy trên mô phỏng. Ba đoạn dốc là ba lần bơm. Cứ 20 mili giây ESP32 so lượng đã bơm với lượng cần. Còn hơn 8 gam thì bơm hết tốc độ, còn dưới 8 gam thì giảm tốc, và tắt sớm khoảng 1,2 gam vì màu trong ống vẫn chảy thêm. Sau đó máy chờ 2 giây cho cân đứng yên rồi mới ghi số. **[→]**

**11. Tự chỉnh điểm tắt.** Con số 1,2 gam chỉ là giá trị ban đầu, vì mỗi bơm chảy thêm một lượng khác nhau. Sau mỗi mẻ, máy đo lượng chảy thêm thật rồi dịch điểm tắt một nửa khoảng cách tới số đó. Biểu đồ là phép thử với bơm mạnh gấp 1,6 lần bình thường. Hai mẻ đầu dư hơn 1,2 gam, từ mẻ thứ tư sai lệch còn không quá 0,4 gam. Không về hẳn 0 được, vì cân 0,1 giây mới có một số, mà trong 0,1 giây đó bơm đã chảy khoảng 0,6 gam. **[→]**

**12. Phần mềm trên ESP32.** Chương trình chia thành ba task và vòng lặp chính. Task điều khiển và task nhận số đo từ Nano chạy trên lõi 1, task mạng chạy riêng trên lõi 0. Khi mất kết nối, việc nối lại có thể mất vài giây. Nhờ tách riêng, trong vài giây đó task điều khiển vẫn tắt bơm đúng lúc. Lệnh pha đi qua hàng đợi, còn lệnh dừng dùng cờ riêng, được xem mỗi 20 mili giây. **[→]**

**13. Xử lý sự cố.** Máy nhận ra sự cố bằng chính cân và cảm biến mức. Ví dụ bơm chạy 6 giây mà cân tăng chưa tới 1 gam thì ống bị nghẹt hoặc hết màu. Cân tụt xuống nhẹ hơn nửa khay rỗng nghĩa là khay đã bị nhấc ra. Nếu nửa giây không nhận được số từ Nano, ví dụ tuột dây, thì ESP32 không còn biết đã bơm bao nhiêu nên tắt bơm ngay. Tất cả đều được xử lý trên ESP32, không cần hỏi server. **[→]**

**14. Tính màu hiển thị.** Trên web, người dùng thấy trước màu sẽ pha ra. Nếu lấy trung bình mã RGB thì kết quả nhạt hơn thực tế, vì màu vẽ hút ánh sáng chứ không phát sáng. Nhóm dùng mô hình Kubelka–Munk, tính ở 16 bước sóng. Đường cam trên hình là hỗn hợp 30 hồng, 70 vàng: vùng xanh bị hút, vùng đỏ dội lại hơn 80%. Số liệu của ba lọ màu đang là ước lượng. Phần này chỉ để hiển thị, số gam bơm không phụ thuộc vào nó. Em xin mời Long trình bày phần mạng. **[→]**

---

## Lượt 3: LONG (slide 15–20)

**15. Các kênh tin MQTT.** Mỗi máy có một nhóm kênh riêng mang mã của máy. Chỉ có một kênh đi xuống là kênh lệnh, sáu kênh còn lại đi lên. Kênh lệnh dùng QoS 1 vì không được mất lệnh dừng. Trạng thái dùng QoS 0, lỡ mất một tin thì nửa giây sau có tin mới. Kết quả mẻ quan trọng hơn cả, nên máy gửi lại mỗi 3 giây cho đến khi server báo đã lưu. **[→]**

**16. Bảo mật đường truyền.** Khi nối vào, máy kiểm tra chứng chỉ của server trước. Đúng server của mình thì mới gửi mã máy và khóa. Mỗi máy có một khóa riêng, nên nếu lộ thì chỉ thu hồi đúng máy đó. Broker cũng chỉ cho máy dùng các kênh mang mã của nó, vì vậy máy này không nghe hay giả được tin của máy khác. **[→]**

**17. Khi mất mạng.** Hình này là một mẻ bị mất mạng giữa chừng. Dòng trên cùng là máy: nó vẫn bơm, khuấy xong rồi cất kết quả vào flash. Server không thấy máy trả lời, sau tối đa khoảng 22 giây thì hiện ngoại tuyến, và quá 90 giây thì tạo cảnh báo. Khi có mạng lại, máy gửi kết quả lên. Trong lúc máy ngoại tuyến, server từ chối lệnh pha mới, để máy không tự bơm khi không có ai đứng cạnh. Nghĩa là mất mạng thì pha nốt được mẻ dở, nhưng không bắt đầu được mẻ mới. **[→]**

**18. Khi mất điện.** Lúc mất điện, chương trình không kịp ghi gì cả. Vì vậy ngay khi bắt đầu mẻ, máy đã ghi sẵn một bản ghi "mất điện". Pha xong thì thay bằng kết quả thật. Nếu điện mất giữa chừng, bản ghi đó còn nguyên và được gửi đi khi có điện lại. Bộ nhớ giữ được 40 mẻ chưa gửi. Đầy thì máy ngừng nhận mẻ mới. **[→]**

**19. Đưa máy mới vào hệ thống.** Mọi máy nạp cùng một bản firmware. Quản trị viên bấm thêm máy trên web và nhận một mã cài đặt. Máy mới tự phát ra một mạng Wi-Fi, tên mạng và mật khẩu in trên nhãn dán ở máy. Người lắp dùng điện thoại vào mạng đó, nhập Wi-Fi của nơi đặt máy và dán mã. Máy khởi động lại, nối vào server, rồi được hiệu chuẩn và giao cho người pha. **[→]**

**20. Tiết kiệm điện.** Phần lớn thời gian máy ở trạng thái chờ. Lúc đó ESP32 giảm xung nhịp từ 240 xuống 80 mê-ga-héc, gửi tin thưa hơn và cho mạch lái động cơ ngủ. Wi-Fi chỉ ngủ ngắn giữa các lần nhận sóng nên máy vẫn nhận được lệnh. Nhóm chưa đo dòng điện thật, nên chưa có con số tiết kiệm được bao nhiêu. Tiếp theo là phần server của bạn Trung. **[→]**

---

## Lượt 4: TRUNG (slide 21–29)

**21. Cấu trúc server.** Server viết bằng Go và đóng thành một chương trình duy nhất, trong đó có cả broker MQTT, giao diện web và cơ sở dữ liệu SQLite. Tin từ máy đi vào broker, qua phần quản lý máy, rồi hoặc được lưu lại, hoặc được đẩy thẳng lên trình duyệt. Broker nằm bên trong nên thêm hay thu hồi một máy có tác dụng ngay. **[→]**

**22. Đường đi của một lệnh pha.** Khi người dùng bấm Pha, server kiểm tra quyền và kiểm tra công thức, tạo mã mẻ rồi gửi lệnh xuống. Máy kiểm tra lại một lần nữa và trả lời nhận hay từ chối. Trong lúc pha, trạng thái đi ngược lên web mỗi nửa giây. Pha xong, server lưu kết quả vào cơ sở dữ liệu rồi mới xác nhận, và lúc đó máy mới xóa bản ghi trong flash. **[→]**

**23. Cơ sở dữ liệu.** Bảng trung tâm là batches, mỗi dòng là một mẻ. Khóa chính gồm mã máy và mã mẻ. Vì máy có thể gửi lại cùng một kết quả nhiều lần, server gặp mã trùng thì bỏ qua, nên lịch sử không bị lặp. Bảng orders ghi ai đã ra lệnh, bảng device_users ghi ai được dùng máy nào. **[→]**

**24. Tài khoản và phân quyền.** Có hai vai trò. Người pha chỉ thấy và điều khiển các máy được giao. Quản trị viên quản lý máy, người dùng và hiệu chuẩn. Quyền được kiểm tra ở server trong từng yêu cầu, nên gọi thẳng API cũng không vượt qua được. Mật khẩu lưu dạng băm, và nhập sai 5 lần thì bị khóa 15 phút. **[→]**

**25. Giao diện điều khiển.** Bên phải là phần chọn màu: người dùng kéo trên đĩa màu hoặc lấy một màu đã lưu, chọn khối lượng rồi bấm Pha. Đĩa chỉ gồm những màu máy pha được từ ba lọ. Ở giữa là hình 3D của máy, chuyển động theo trạng thái thật mà máy gửi lên. **[→]**

**26. Theo dõi nhiều máy.** Trang danh sách cho thấy tất cả các máy cùng lúc. Trong ảnh, máy 1 vừa bơm xong, máy 2 đang bơm xanh lơ, còn máy 3 bị nghẹt ống và sắp hết vàng. Server xem lại các máy mỗi 10 giây và tự mở cảnh báo, hết sự cố thì cảnh báo tự đóng. Riêng mẻ lỗi thì đóng khi mẻ sau pha xong hoặc người dùng bấm đã xem. **[→]**

**27. Phương pháp kiểm thử.** Chưa có máy hoàn chỉnh nên nhóm làm máy ảo. Cùng một file firmware của ESP32 được biên dịch theo hai cách: cho ESP32 thật, và cho Linux. Trên Linux, Nano, cân và bơm được giả lập, gửi số theo đúng định dạng của Nano thật. Nhờ vậy logic điều khiển được kiểm tra chính là logic sẽ nạp vào máy. Server và máy ảo có 50 bài test tự động, chạy lại mỗi lần đẩy code lên GitHub. **[→]**

**28. Kết quả.** Bảng bên trái là 18 mẻ pha trên mô phỏng, mỗi loại ba lần. Sai lệch lớn nhất của một màu là 0,44 gam. Bên phải là các sự cố nhóm chủ động tạo ra, máy đều dừng hoặc giữ được kết quả đúng như thiết kế. Đây là sai số của thuật toán trên mô hình dòng chảy giả lập. Máy thật có rung, bọt khí và nhiễu cân nên sai số sẽ lớn hơn. **[→]**

**29. Hạn chế và hướng phát triển.** Việc lớn nhất còn lại là lắp máy thật. Nhóm đã kiểm tra riêng một board ESP32 và chạy thử tín hiệu điều khiển bơm, nhưng mạch hai board chưa lắp và firmware chính chưa nạp. Tốc độ bơm trong mô phỏng cũng là giả định, nên khi có bơm thật phải đo và chỉnh lại. Tiếp đó là đo màu thật để thay số liệu ước lượng, thêm nút cắt nguồn động cơ không phụ thuộc phần mềm, và đo điện năng tiêu thụ. Bây giờ em xin demo. **[→]**

### 30. Demo

| Làm | Nói |
|---|---|
| Mở **Các máy** | Ba máy đang trực tuyến, mỗi máy là một chương trình firmware chạy riêng. |
| Vào **Máy ảo 1**, chọn **Cam**, cỡ **30**, bấm **Pha 30 g Cam** | Em pha 30 gam màu cam, gồm 9 gam hồng và 21 gam vàng. |
| Chỉ số gam và hình 3D | Số này là số cân máy gửi lên mỗi nửa giây. |
| Kéo xuống các khung MQTT | Đây là lệnh vừa gửi xuống, bên cạnh là trạng thái gửi về. |
| Sang terminal, Enter lệnh `nghet 1` đã gõ sẵn | Em làm nghẹt ống trên máy 2. |
| Vào **Máy ảo 2**, pha **Cam 30 g** | Khoảng 8 giây sau máy tự tắt bơm và báo nghẹt ống. |
| Mở **Cảnh báo**, rồi **Lịch sử** | Cảnh báo đã hiện ở đây. Mẻ của máy 1 vẫn hoàn thành bình thường. |

**Demo hỏng** thì nói theo ảnh trên slide 30 và slide 26.

Bấm sang trang cuối: **Phần trình bày của nhóm em đến đây là hết. Em cảm ơn thầy cô và các bạn đã lắng nghe.**

---

## Câu hỏi dự kiến

### Mạng (Long)

| Câu hỏi | Trả lời ngắn | Slide |
|---|---|---|
| Sao dùng MQTT mà không dùng HTTP? | Với HTTP, ESP32 phải hỏi liên tục mới biết có lệnh. MQTT đẩy lệnh xuống ngay, có sẵn QoS và báo mất kết nối. | 15 |
| Kết quả quan trọng sao lại dùng QoS 0? | Thư viện PubSubClient chỉ gửi được QoS 0. Máy tự gửi lại đến khi server báo đã lưu. QoS 1 chỉ báo tin đã tới broker, chưa chắc đã vào cơ sở dữ liệu. | 15, 22 |
| QoS 1 gửi trùng thì có pha hai lần không? | Không. Máy so mã mẻ với mẻ gần nhất, trùng thì bỏ. | 15 |
| 22 giây ở đâu ra? | Máy hẹn liên lạc ít nhất mỗi 15 giây, broker chờ gấp 1,5 lần rồi mới coi là mất. Kết nối đóng hẳn thì biết ngay. | 17 |
| Sao không mua chứng chỉ? | Chỉ máy của nhóm nối vào, nên server tự lập nơi cấp chứng chỉ. Chứng chỉ gốc nằm trong mã cài đặt. | 16 |
| Lấy được board thì có đọc được khóa không? | Có, vì flash chưa mã hóa. Khi đó thu hồi khóa trên web. Bật mã hóa flash phải ghi eFuse, không quay lại được, nên nhóm chưa làm. | 16 |
| Có điện lại sao không bơm tiếp? | Máy không biết khay đã bị thay hay đổ đi chưa. | 18 |
| Sao không dùng deep sleep? | Wi-Fi tắt thì không nhận được lệnh. | 20 |

### Thiết bị (Tuấn Anh)

| Câu hỏi | Trả lời ngắn | Slide |
|---|---|---|
| Sao không bơm theo thời gian? | Lưu lượng đổi theo độ đặc của màu, độ mòn ống và mức màu. Cân đo trực tiếp số gam. | 10 |
| Số 1,2 g ở đâu ra? | Bơm chậm chảy khoảng 3,9 g/giây, dòng tắt dần với hằng số 0,3 giây, tích lại gần 1,2 g. Đó là số ban đầu theo mô hình, sau đó máy tự chỉnh. | 10, 11 |
| Sao chỉ dịch nửa đường? | Để một mẻ bất thường không kéo lệch hẳn. Điểm tắt cũng bị giới hạn trong khoảng 0,3–3 g. | 11 |
| Sao không dùng PID? | Bơm chỉ thêm được, không rút lại được, nên quan trọng là không vượt. Hai tốc độ và tắt sớm là đủ. | 10 |
| Hai người cùng bấm Pha một lúc? | Các lệnh cùng qua một khóa trên ESP32, chỉ một lệnh được nhận. Có bài test cho trường hợp này. | 12 |
| Sao phải dùng hai board? | Cảm biến chạy 5 V, nối thẳng vào Nano được. ESP32 dành cho bơm và mạng. Đổi lại có thêm một dây UART, nên phải có mã kiểm tra và luật nửa giây. | 6 |
| Tuột dây giữa Nano và ESP32 thì sao? | Quá 0,5 giây không có tin đúng thì tắt bơm và báo mất số cân. Có bài test cho cả tuột dây lẫn dây nhiễu. | 13 |
| Dừng khẩn cấp thế nào? | Bấm Dừng trên web. Mất mạng thì phải cắt điện máy. Nên có thêm nút cắt nguồn động cơ, hiện nhóm chưa có. | 29 |
| Màu trên web có đúng màu thật không? | Mới gần đúng. Mã màu ba lọ và độ tán xạ là ước lượng, phải đo mẫu thật để chỉnh. | 14, phụ lục A, B |
| Pha được mọi màu không? | Không, chỉ các màu trộn được từ ba lọ này. | 25 |

### Server, giao diện, kiểm thử (Trung)

| Câu hỏi | Trả lời ngắn | Slide |
|---|---|---|
| Có REST rồi sao còn WebSocket? | REST hợp với hành động: hỏi một lần, trả lời một lần. Số gam đổi liên tục thì server tự đẩy qua WebSocket. | 22 |
| Sao web không nối thẳng MQTT? | Khóa sẽ lộ ra trình duyệt, và không có chỗ kiểm tra quyền, lưu lịch sử. | 4 |
| Server hỏng thì sao? | Máy pha nốt mẻ đang làm và giữ kết quả, tối đa 40 mẻ. Không pha được mẻ mới cho tới khi server chạy lại. Cơ sở dữ liệu được sao lưu mỗi ngày, giữ 14 bản. | 21 |
| SQLite có chịu nổi nhiều máy không? | Server chỉ ghi khi có mẻ xong hoặc có người thao tác. Đã thử 20 máy ảo pha liên tục 8 phút: 274 lệnh, đủ 274 mẻ. | 23 |
| Gọi thẳng API pha 5000 g thì sao? | Server trả lỗi. Nếu lọt xuống thì máy cũng từ chối. | 22 |
| Mô phỏng thì chứng minh được gì? | Chứng minh logic điều khiển, giao thức và xử lý lỗi. Chưa chứng minh được sai số cân thật và việc chia lõi trên chip thật. | 27, 28 |
| Đã chạy trên ESP32 thật chưa? | Firmware biên dịch được cho ESP32 nhưng chưa nạp, bản cho Nano cũng vậy. Nhóm mới kiểm tra riêng board và tín hiệu điều khiển bơm. | 29, phụ lục E |

Không ai biết câu trả lời thì nói "phần này nhóm em chưa làm", không đoán.
