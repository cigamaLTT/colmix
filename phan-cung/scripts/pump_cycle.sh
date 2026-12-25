#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")/.."
mkdir -p .tmp logs build
export TMPDIR="$PWD/.tmp"
port="${1:-/dev/ttyUSB0}"
arduino-cli --config-file arduino-cli.yaml compile --fqbn esp32:esp32:esp32 --build-path "$PWD/build/pump_cycle" tests/pump_cycle
.venv-compat/bin/esptool.py --port "$port" --baud 460800 write_flash --flash_mode keep --flash_freq keep --flash_size keep 0x10000 build/pump_cycle/pump_cycle.ino.bin
