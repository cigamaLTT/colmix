#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")"
mkdir -p logs build .tmp
export TMPDIR="$PWD/.tmp"
export PYTHONDONTWRITEBYTECODE=1
case "${1:-build}" in
  build)
    arduino-cli --config-file arduino-cli.yaml compile --fqbn esp32:esp32:esp32 --build-path "$PWD/build/smoke" tests/smoke 2>&1 | tee logs/compile.log
    ;;
  build-diagnostics)
    variant="${2:-wifi}"
    case "$variant" in
      wifi) extra=() ;;
      ble) extra=(--build-property build.extra_flags=-DTEST_BLE_ONLY) ;;
      classic) extra=(--build-property build.extra_flags=-DTEST_CLASSIC_ONLY) ;;
      *) echo 'Variant must be wifi, ble, or classic' >&2; exit 2 ;;
    esac
    arduino-cli --config-file arduino-cli.yaml compile --fqbn esp32:esp32:esp32 "${extra[@]}" --build-path "$PWD/build/diagnostics-$variant" tests/diagnostics 2>&1 | tee "logs/diagnostics-$variant-compile.log"
    ;;
  identify)
    .venv/bin/esptool --port "${2:-/dev/ttyUSB0}" --baud 115200 --no-stub flash-id 2>&1 | tee logs/chip-identification.log
    ;;
  monitor)
    exec .venv/bin/python -m serial.tools.miniterm "${2:-/dev/ttyUSB0}" 115200
    ;;
  *) echo 'Usage: ./check.sh [build|build-diagnostics|identify|monitor] [variant-or-serial-port]' >&2; exit 2 ;;
esac
