#!/usr/bin/env bash
# Đưa bài giải thích code lên server. Link không đổi, chạy lại mỗi khi sửa file HTML.
# Dùng: scripts/publish_doc.sh [file.html]
set -euo pipefail
file="${1:-$(dirname -- "$0")/../simulation/docs/giai-thich-code.html}"
server=cigamaltt@136.69.187.171
key=~/.ssh/google_compute_engine
url=https://phamau.136-69-187-171.sslip.io/

# Tải lên file tạm rồi mới đổi tên, để người đang xem không gặp trang dở dang.
ssh -o IdentitiesOnly=yes -i "$key" "$server" \
  'cat > /var/www/phamau/.new && chmod 644 /var/www/phamau/.new && mv /var/www/phamau/.new /var/www/phamau/index.html' < "$file"

if curl -fsS "$url" | cmp -s - "$file"; then
  echo "Đã cập nhật: $url"
else
  echo "Đã tải lên nhưng trang chưa khớp, kiểm tra lại: $url" >&2
  exit 1
fi
