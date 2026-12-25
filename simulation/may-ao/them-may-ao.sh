#!/usr/bin/env bash
# Chạy một ESP32 ảo.   ./them-may-ao.sh 4 '<mã cài đặt lấy từ web>'
# Lần sau chạy lại thì không cần mã cài đặt nữa.
set -e
cd "$(dirname "$0")"
may=du-lieu/may-ao-$1
mkdir -p "$may"
[ -z "${2:-}" ] || echo "$2" > "$may/cai-dat.json"
[ -p "$may/lenh" ] || mkfifo "$may/lenh"
# <> giữ ống lệnh luôn mở, để chưa ai gõ gì thì máy vẫn chạy
SETUP=$(cat "$may/cai-dat.json") NVS=$may exec build/may-ao <> "$may/lenh" > "$may/nhat-ky.txt" 2>&1
