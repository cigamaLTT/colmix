#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")/.."
(cd backups && sha256sum --check original-flash.sha256)
.venv-compat/bin/esptool.py --port "${1:-/dev/ttyUSB0}" --baud 460800 write_flash --flash_mode keep --flash_freq keep --flash_size keep 0 backups/original-flash.bin
.venv-compat/bin/esptool.py --port "${1:-/dev/ttyUSB0}" verify_flash 0 backups/original-flash.bin
