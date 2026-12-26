// Các kiểu dữ liệu dùng chung. Phải để riêng: Arduino tự chèn khai báo hàm lên đầu file .ino,
// trước cả các struct trong file đó, nên để chung thì không biên dịch được cho ESP32 thật.
#pragma once

// Cài đặt riêng của từng máy, nhập một lần. Nhờ vậy mọi máy dùng chung một bản firmware.
struct Setup {
  char wifiName[33];
  char wifiPass[65];
  char host[64];  // địa chỉ server
  int port;
  char id[16];    // mã máy, ví dụ may-01, cũng là tên tài khoản MQTT
  char key[40];   // khóa của máy, là mật khẩu MQTT
  char ca[1200];  // chứng chỉ để nhận ra đúng server của mình (TLS)
};

// Hệ số hiệu chuẩn: mỗi máy lắp ráp một khác nên phải đo rồi lưu vào flash của máy đó.
struct Calibration {
  bool ready;               // đã cân chỉnh xong. Máy thật mà chưa xong thì không cho bơm
  float scaleZero;          // số HX711 đọc được khi bàn cân trống
  float scalePerGram;       // số HX711 tăng thêm cho mỗi gam
  float trayGram;           // khay rỗng cộng thanh khuấy
  float gramPerPercent[3];  // 1% mức màu trong chai là bao nhiêu gam
  float stopEarly[3];       // tắt bơm sớm bao nhiêu gam, máy tự chỉnh sau mỗi mẻ
};

// Lệnh pha một mẻ, đến từ web
struct Command {
  char id[24];
  char name[17];
  float target[3];  // số gam cần bơm
  uint8_t testMotor;    // quay thử một động cơ: 1, 2, 3 là bơm C, M, Y; 4 là khuấy. 0 là pha như thường
  float testSeconds;
  bool calibrating; // mẻ thử một bơm khi hiệu chuẩn: không khuấy, lấy luôn số vừa đo
};

// Kết quả một mẻ, lưu trong flash đến khi server xác nhận đã nhận.
struct Result {
  uint32_t order;  // số thứ tự của mẻ, tăng dần; 0 là ô trống
  char id[24];
  char name[17];
  char state[12];
  char error[20];
  float pumped[3];
  float target[3];
  uint32_t endedAt;  // giờ Unix lấy từ Internet
};
