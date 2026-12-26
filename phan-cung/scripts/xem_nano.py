"""Xem số từ Arduino Nano ngay trên terminal. Dừng: Ctrl+C.

Chạy: python3 phan-cung/scripts/xem_nano.py [cổng]     mặc định /dev/ttyUSB0
Nhấn Enter lúc bàn cân trống để lấy lại mốc 0.
Dòng gốc được ghi vào phan-cung/logs/nano.txt. Định dạng dòng: xem simulation/nano/nano.ino.
"""
import os
import select
import sys
import termios
import time
from pathlib import Path

ZERO = 161518        # số thô lúc cân trống, đo ngày 26/12/2026
PER_GRAM = 999.38    # số thô cho mỗi gam, khớp với 4 vật 41; 77,1; 110,3; 260,3 g
PORT = sys.argv[1] if len(sys.argv) > 1 else "/dev/ttyUSB0"
LOG = Path(__file__).parent.parent / "logs/nano.txt"


def parse(line):
    """Trả về (số thô, cảm biến, µs), hoặc None nếu dòng hỏng."""
    try:
        text, check = line.split("*")
        total = 0
        for c in text:
            total ^= ord(c)
        raw, sensor, echo = map(int, text.split())
        return (raw, sensor, echo) if total == int(check, 16) and sensor in (0, 1, 2) else None
    except ValueError:
        return None


def main():
    fd = os.open(PORT, os.O_RDONLY | os.O_NOCTTY | os.O_NONBLOCK)
    mode = termios.tcgetattr(fd)
    mode[0] = mode[1] = mode[3] = 0
    mode[2] = termios.CS8 | termios.CREAD | termios.CLOCAL
    mode[4] = mode[5] = termios.B38400
    termios.tcsetattr(fd, termios.TCSAFLUSH, mode)
    time.sleep(0.3)
    termios.tcflush(fd, termios.TCIFLUSH)  # bỏ các dòng cũ còn kẹt trong bộ đệm lúc vừa mở cổng
    LOG.parent.mkdir(exist_ok=True)
    print(f"Đang nghe {PORT}, 38400 baud. Enter lúc cân trống: về 0. Ctrl+C: dừng. Đừng nạp code khi còn mở.\n")
    waiting, cm, bad, shown, last = None, ["?", "?", "?"], 0, 0, time.time()
    zero, recent, keys = ZERO, [], [sys.stdin] if sys.stdin.isatty() else []
    with LOG.open("a") as log:
        while True:
            ready = select.select([fd, *keys], [], [], 1)[0]
            if sys.stdin in ready:
                sys.stdin.readline()
                if recent:
                    zero = sum(recent) / len(recent)
                    print(f"--- Lấy mốc 0 mới: {zero:.0f}")
            if fd in ready:
                text = os.read(fd, 4096).decode("ascii", "replace")
                if waiting is None:  # mở cổng giữa chừng một dòng: bỏ phần dở
                    if "\n" not in text:
                        continue
                    text = text.split("\n", 1)[1]
                waiting = (waiting or "") + text
            elif not ready and time.time() - last > 3:
                print("... không có dữ liệu. Nano mất điện hoặc cân hở dây?")
                last = time.time()
            while waiting and "\n" in waiting:
                line, waiting = waiting.split("\n", 1)
                log.write(f"{time.time():.2f} {line}\n")
                log.flush()
                got = parse(line)
                if not got:
                    bad += 1
                    continue
                last = time.time()
                raw, sensor, echo = got
                recent = [*recent, raw][-10:]  # trung bình một giây cho số đỡ nhảy
                gram = (sum(recent) / len(recent) - zero) / PER_GRAM
                cm[sensor] = f"{echo / 58:.1f} cm" if echo else "KHÔNG DỘI"
                if time.time() - shown >= 0.5:
                    shown = time.time()
                    print(f"{time.strftime('%H:%M:%S')}  CÂN {gram:8.1f} g   (số thô {raw})   "
                          f"siêu âm C {cm[0]:>9}  M {cm[1]:>9}  Y {cm[2]:>9}   dòng hỏng {bad}")


try:
    main()
except KeyboardInterrupt:
    print("\nĐã dừng.")
except OSError as error:
    print(f"Không mở được {PORT}: {error}. Cắm lại USB, hoặc đóng chương trình khác đang dùng cổng này.")
