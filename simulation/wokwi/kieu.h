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
};

// Lệnh pha một mẻ, đến từ web hoặc từ nút bấm
struct Command {
  char id[24];
  char name[17];
  float target[3];  // số gam cần bơm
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
