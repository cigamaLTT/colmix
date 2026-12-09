#!/usr/bin/env bash
# Chạy cả hệ thống trên một máy tính, không cần Wokwi và không cần mạng:
#   các ESP32 ảo  ->  server Go (có sẵn MQTT broker)  ->  http://localhost:8090
#
# SO_MAY=5 ./chay.sh   chạy 5 máy thay vì 3
# Dữ liệu (database, flash của từng máy) nằm trong du-lieu/, xóa thư mục đó là làm lại từ đầu.
set -e
cd "$(dirname "$0")"
export ADDR=${ADDR:-localhost:8090} MQTT_PORT=${MQTT_PORT:-18884}
export MQTT_ADDR=127.0.0.1:$MQTT_PORT DB=$PWD/du-lieu/colmix.db OLD_DB=$PWD/../server/gouache-cmy.db
# Lần chạy đầu, server tự tạo tài khoản admin và in mật khẩu ra màn hình này.
# Quên mật khẩu: DB=du-lieu/colmix.db build/colmix mat-khau admin
umask 077   # du-lieu/ có khóa của các máy, chỉ tài khoản này đọc được
mkdir -p du-lieu
echo $$ > du-lieu/chay.pid

echo "Đang biên dịch..."
./bien-dich.sh

trap 'kill $(jobs -p) 2>/dev/null' EXIT

# Máy nào chưa có thì thêm vào database và giữ lại mã cài đặt cho nó
for i in $(seq "${SO_MAY:-3}"); do
  may=du-lieu/may-ao-$i
  mkdir -p "$may"
  [ -s "$may/cai-dat.json" ] || build/colmix them-may "Máy ảo $i" > "$may/cai-dat.json"
done

build/colmix &
server=$!
sleep 0.5
for i in $(seq "${SO_MAY:-3}"); do ./them-may-ao.sh "$i" & done

sleep 1
cat <<E2

Mở http://$ADDR
Gõ số thứ tự máy rồi lệnh, ví dụ:
  1 nghet 1     máy 1 bị nghẹt ống       1 nghet 0   hết nghẹt
  2 vang 19     máy 2 gần hết vàng       2 vang 5    gần đầy (cũng có: xanh, hong)
  3 wifi 0      máy 3 mất mạng           3 wifi 1    có mạng lại
  1 nut 14      bấm nút Bắt đầu trên máy 1 (13 là Chọn màu, 4 là Dừng)
E2
while read -r i lenh; do
  if [ -p "du-lieu/may-ao-$i/lenh" ]; then echo "$lenh" > "du-lieu/may-ao-$i/lenh"; else echo "Không có máy ảo $i"; fi
done
wait $server   # chạy ngầm thì không có bàn phím. Server dừng thì cả script dừng
