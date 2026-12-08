#!/usr/bin/env bash
# Chạy một ESP32 ảo.   ./them-may-ao.sh 4 '<mã cài đặt lấy từ web>'
# Lần sau chạy lại thì không cần mã nữa. Bỏ trống mã thì máy mở trang cài đặt như máy thật mới mua:
# máy 4 ở http://localhost:8104, dán mã vào đó.
set -e
cd "$(dirname "$0")"
umask 077   # trong flash của máy có khóa
may=du-lieu/may-ao-$1
mkdir -p "$may"
[ -z "${2:-}" ] || echo "$2" > "$may/cai-dat.json"
[ ! -s "$may/cai-dat.json" ] || export SETUP=$(cat "$may/cai-dat.json")
[ -p "$may/lenh" ] || mkfifo "$may/lenh"
# <> giữ ống lệnh luôn mở, để chưa ai gõ gì thì máy vẫn chạy
TRANG_CAI_DAT=$((8100 + $1)) NVS=$may exec build/may-ao <> "$may/lenh" > "$may/nhat-ky.txt" 2>&1
