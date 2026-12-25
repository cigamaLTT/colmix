#!/usr/bin/env bash
# Chạy demo và đưa lên https://maypha.136-69-187-171.sslip.io (có đăng nhập).
# Không có mạng thì vẫn dùng được ở http://localhost:8080
cd "$(dirname "$0")/simulation/may-ao"

# Đang chạy sẵn một bản thì tắt nó trước, để không tranh cổng
if pkill -x -f 'build/esp32'; then
  echo "Tắt bản đang chạy..."
  sleep 3
fi

while :; do
  ssh -N -i ~/.ssh/google_compute_engine -o IdentitiesOnly=yes -o BatchMode=yes \
    -o ExitOnForwardFailure=yes -o ServerAliveInterval=10 -o ServerAliveCountMax=3 \
    -R 127.0.0.1:18795:127.0.0.1:8080 cigamaltt@136.69.187.171 2>/dev/null
  sleep 3   # rớt mạng thì tự nối lại
done &
tunnel=$!
trap 'pkill -P $tunnel; kill $tunnel' EXIT 2>/dev/null

echo "Trên mạng: https://is.gd/maypha"
./chay.sh
