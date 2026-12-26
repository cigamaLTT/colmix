"""Vẽ sơ đồ mạch COLMIX: tạo so-do-mach.html (trang đọc) và so-do-mach-a3.svg (một tờ A3).

Chạy: python3 ve_mach.py
Script dừng nếu số chân khác với firmware, hoặc có tín hiệu chỉ nối một đầu.
"""
import re
from collections import defaultdict
from html import escape
from pathlib import Path

HERE = Path(__file__).parent
FIRMWARE = HERE / "../../simulation/wokwi/sketch.ino"

# Tín hiệu -> GPIO. Phải khớp với firmware, trừ hai tín hiệu mới của mạch này.
PINS = {
    "PWM_C": 25, "PWM_M": 27, "PWM_Y": 32, "STIR": 33,
    "TRIG_C": 16, "TRIG_M": 17, "TRIG_Y": 18,
    "ECHO_C": 34, "ECHO_M": 35, "ECHO_Y": 36,
    "HX_DT": 19, "HX_SCK": 23, "SDA": 21, "SCL": 22,
    "SELECT": 13, "START": 14, "STOP": 4,
    "VM_OK": 39, "nFAULT": 26,
}
NEW = {"VM_OK", "nFAULT"}  # firmware chưa đọc

nets = defaultdict(set)  # tên tín hiệu -> các khối có nối tới


class Block:
    def __init__(self, name, w, h):
        self.name, self.w, self.h, self.out = name, w, h, []

    def add(self, s):
        self.out.append(s)

    def wire(self, *pts, cls="w"):
        self.add(f'<polyline class="{cls}" points="{" ".join(f"{x},{y}" for x, y in pts)}"/>')

    def dot(self, x, y):
        self.add(f'<circle class="d" cx="{x}" cy="{y}" r="3.2"/>')

    def text(self, x, y, s, cls="t", anchor="start"):
        self.add(f'<text class="{cls}" x="{x}" y="{y}" text-anchor="{anchor}">{escape(s)}</text>')

    def box(self, x, y, w, h, ref="", value=""):
        self.add(f'<rect class="b" x="{x}" y="{y}" width="{w}" height="{h}"/>')
        if ref:
            self.text(x + w / 2, y + h / 2 - 2, ref, "r", "middle")
        if value:
            self.text(x + w / 2, y + h / 2 + 15, value, "t", "middle")

    def gnd(self, x, y):
        self.add(f'<path class="c" d="M{x} {y}v6M{x-10} {y+6}h20M{x-6} {y+10}h12M{x-2} {y+14}h4"/>')

    def power(self, x, y, name, down=False):
        s = 1 if down else -1
        self.add(f'<path class="p" d="M{x} {y}v{8*s}M{x-10} {y+8*s}h20"/>')
        self.text(x, y + (24 if down else -13), name, "pt", "middle")

    def tag(self, x, y, name, left=False):
        """Nhãn tín hiệu. left: nhãn nằm bên trái điểm nối."""
        nets[name].add(self.name)
        w = 9 * len(name) + 18
        s = -1 if left else 1
        self.add(f'<path class="g" d="M{x} {y}l{8*s} -10h{(w-8)*s}v20h{-(w-8)*s}z"/>')
        self.text(x + s * (w / 2 + 3), y + 4.5, name, "gt", "middle")

    def res_h(self, x, y, label, w=50):
        self.wire((x, y), (x + 8, y)); self.wire((x + w - 8, y), (x + w, y))
        self.add(f'<rect class="b" x="{x+8}" y="{y-6}" width="{w-16}" height="12"/>')
        self.text(x + w / 2, y - 11, label, "t", "middle")

    def res_v(self, x, y, label, h=45):
        self.wire((x, y), (x, y + 6)); self.wire((x, y + h - 6), (x, y + h))
        self.add(f'<rect class="b" x="{x-6}" y="{y+6}" width="12" height="{h-12}"/>')
        self.text(x + 11, y + h / 2 + 4, label)

    def cap(self, x, y, label, h=50, polar=False, ground=True):
        m = y + h / 2
        self.wire((x, y), (x, m - 4)); self.wire((x, m + 4), (x, y + h))
        self.add(f'<path class="c2" d="M{x-10} {m-4}h20M{x-10} {m+4}h20"/>')
        if polar:
            self.text(x - 13, m - 7, "+", "t", "middle")
        self.text(x + 14, m + 5, label)
        if ground:
            self.gnd(x, y + h)

    def motor(self, x, y, ref, value):
        self.add(f'<circle class="b" cx="{x}" cy="{y}" r="17"/>')
        self.text(x, y + 5, "M", "r", "middle")
        self.text(x + 28, y - 2, ref, "r"); self.text(x + 28, y + 15, value)

    def svg(self, label):
        return (f'<svg viewBox="0 0 {self.w} {self.h}" style="min-width:{min(self.w, 760)}px;max-width:{self.w * 1.12:.0f}px" role="img" '
                f'aria-label="{escape(label)}">{"".join(self.out)}</svg>')


# ---------- 1. Nguồn ----------
P = Block("nguon", 1120, 400)
P.box(20, 55, 70, 70, "J1", "12 V")
P.wire((90, 80), (110, 80)); P.wire((90, 108), (105, 108), (105, 125)); P.gnd(105, 125)
P.wire((110, 80), (165, 80)); P.add('<rect class="b" x="118" y="73" width="39" height="14"/><path class="c" d="M118 80h39"/>')
P.text(137, 64, "F1 T2A", "t", "middle")
P.wire((165, 80), (190, 80)); P.add('<path class="c f" d="M190 71v18l16 -9z"/><path class="c2" d="M206 71v18"/>')
P.text(198, 64, "D1 SS54", "t", "middle")
P.wire((206, 80), (360, 80)); P.dot(250, 80); P.cap(250, 80, "C1 470µ", polar=True)
P.power(290, 80, "+12V"); P.dot(290, 80); P.dot(335, 80); P.wire((335, 80), (335, 290), (360, 290))
P.box(360, 50, 140, 70, "U4 XL4016", "chỉnh 9,0 V"); P.gnd(430, 120)
P.wire((500, 80), (625, 80)); P.dot(545, 80); P.cap(545, 80, "C2 470µ", polar=True)
P.add('<path class="c2" d="M625 80L686 73M681 80V70M653 76V50M640 50h26"/><circle class="d" cx="625" cy="80" r="3.2"/><circle class="d" cx="681" cy="80" r="3.2"/>')
P.text(653, 40, "S1 dừng khẩn (NC, tự giữ)", "r", "middle")
P.wire((681, 80), (1000, 80)); P.dot(730, 80); P.cap(730, 80, "C3 470µ", polar=True)
P.dot(870, 80); P.res_v(870, 80, "R1 22k"); P.dot(870, 135); P.wire((870, 125), (870, 145))
P.wire((870, 135), (950, 135)); P.tag(950, 135, "VM_OK"); P.res_v(870, 145, "R2 10k"); P.gnd(870, 190)
P.power(1000, 80, "VM (9 V)"); P.text(1016, 84, "tới U2, U3")
P.box(360, 260, 140, 70, "U5 buck", "5,0 V / 2 A"); P.gnd(430, 330)
P.wire((500, 290), (640, 290)); P.dot(545, 290); P.cap(545, 290, "C4 470µ", polar=True)
P.dot(610, 290); P.power(610, 290, "+5V")
P.add('<path class="c2" d="M640 290a24 24 0 0 1 48 0"/><circle class="d" cx="640" cy="290" r="3.2"/><circle class="d" cx="688" cy="290" r="3.2"/>')
P.text(664, 316, "JP1: tháo khi", "t", "middle"); P.text(664, 332, "cắm USB", "t", "middle")
P.wire((688, 290), (760, 290)); P.box(760, 255, 180, 70, "ESP32 devkit", "chân 5V → LDO → 3V3"); P.gnd(850, 325)
P.wire((940, 290), (1000, 290)); P.power(1000, 290, "+3V3"); P.text(1016, 294, "HX711, kéo lên")
P.text(20, 375, "Mọi GND gặp nhau ở một điểm duy nhất tại cực âm của U4. Dây về của động cơ đi riêng, không chung với dây về của HX711.", "n")

# ---------- 2. ESP32 ----------
E = Block("esp", 700, 440)
E.box(230, 20, 240, 400)
E.text(350, 215, "U1", "r", "middle"); E.text(350, 233, "ESP32 devkit", "t", "middle"); E.text(350, 250, "(D0WDQ6, CH340)", "t", "middle")
left = ["ECHO_C", "ECHO_M", "ECHO_Y", "VM_OK", "nFAULT", "HX_DT", "SELECT", "START", "STOP"]
right = ["PWM_C", "PWM_M", "PWM_Y", "STIR", "TRIG_C", "TRIG_M", "TRIG_Y", "HX_SCK", "SDA", "SCL"]
for i, n in enumerate(left):
    y = 50 + i * 30
    E.wire((180, y), (230, y)); E.tag(180, y, n, left=True)
    E.text(238, y + 5, f"IO{PINS[n]}" + (" mới" if n in NEW else ""), "t")
for i, n in enumerate(right):
    y = 50 + i * 30
    E.wire((470, y), (520, y)); E.tag(520, y, n); E.text(462, y + 5, f"IO{PINS[n]}", "t", "end")
E.wire((230, 365), (150, 365)); E.power(150, 365, "+5V (qua JP1)"); E.text(238, 370, "5V")
E.wire((230, 395), (150, 395), ); E.gnd(150, 395); E.text(238, 400, "GND")
E.wire((470, 380), (550, 380)); E.power(550, 380, "+3V3"); E.text(462, 385, "3V3", "t", "end")

# ---------- 3. Lái động cơ ----------
D = Block("lai", 1120, 650)
def driver(y0, ref, a, b, first):
    D.box(420, y0 + 55, 180, 225, ref, "DRV8833")
    D.wire((510, y0 + 55), (510, y0 + 25), (40, y0 + 25)); D.dot(510, y0 + 25)
    D.power(510, y0 + 25, "VM (9 V)"); D.cap(40, y0 + 25, "10µ", 50)
    D.text(528, y0 + 72, "VM", "t"); D.text(510, y0 + 274, "GND", "t", "middle"); D.gnd(510, y0 + 280)
    for k, (net, mref, mval) in enumerate((a, b)):
        ch, y = "AB"[k], y0 + 80 + 80 * k
        D.tag(190, y, net, left=True); D.wire((190, y), (420, y)); D.dot(250, y)
        D.res_v(250, y, "10k", 40); D.gnd(250, y + 40)
        D.wire((420, y + 25), (385, y + 25)); D.gnd(385, y + 25)
        D.text(428, y + 5, f"{ch}IN1"); D.text(428, y + 30, f"{ch}IN2")
        D.text(592, y + 5, f"{ch}OUT1", "t", "end"); D.text(592, y + 55, f"{ch}OUT2", "t", "end")
        D.wire((600, y), (860, y), (860, y + 8)); D.wire((600, y + 50), (860, y + 50), (860, y + 42))
        D.dot(740, y); D.dot(740, y + 50); D.cap(740, y, "100n", 50, ground=False)
        D.motor(860, y + 25, mref, mval)
    y = y0 + 240
    D.wire((420, y), (380, y)); D.res_h(330, y, "10k"); D.wire((330, y), (315, y)); D.power(315, y, "+3V3"); D.text(428, y + 5, "nSLEEP")
    y = y0 + 265
    D.tag(190, y, "nFAULT", left=True); D.wire((190, y), (420, y)); D.text(428, y + 5, "nFAULT")
    if first:
        D.dot(230, y); D.res_v(230, y, "10k", 36); D.power(230, y + 36, "+3V3", down=True)
    y = y0 + 260
    D.text(592, y + 5, "xISEN", "t", "end"); D.wire((600, y), (640, y)); D.res_h(640, y, "0,2 Ω mỗi kênh"); D.wire((690, y), (720, y)); D.gnd(720, y)
driver(10, "U2", ("PWM_C", "M1", "bơm C, xanh lơ"), ("PWM_M", "M2", "bơm M, hồng"), True)
driver(345, "U3", ("PWM_Y", "M3", "bơm Y, vàng"), ("STIR", "M4", "khuấy, chỉ bật và tắt"), False)

# ---------- 4. Mức màu ----------
S = Block("muc", 1120, 215)
for i, c in enumerate("CMY"):
    x = 20 + 375 * i
    S.box(x, 45, 110, 135); S.text(x + 10, 66, f"U{7+i}", "r"); S.text(x + 10, 172, "HC-SR04")
    for y, n in ((75, "VCC"), (100, "TRIG"), (130, "ECHO"), (155, "GND")):
        S.text(x + 102, y + 5, n, "t", "end")
    S.wire((x + 110, 75), (x + 135, 75), (x + 135, 48)); S.power(x + 135, 48, "+5V")
    S.wire((x + 110, 100), (x + 245, 100)); S.tag(x + 245, 100, f"TRIG_{c}")
    S.wire((x + 110, 130), (x + 140, 130)); S.res_h(x + 140, 130, "1k"); S.wire((x + 190, 130), (x + 245, 130)); S.tag(x + 245, 130, f"ECHO_{c}")
    S.dot(x + 210, 130); S.res_v(x + 210, 130, "2k"); S.gnd(x + 210, 175)
    S.wire((x + 110, 155), (x + 130, 155), (x + 130, 165)); S.gnd(x + 130, 165)

# ---------- 5. Cân ----------
H = Block("can", 740, 290)
H.add('<path class="w" d="M120 60L190 140L120 220L50 140Z"/>')
for cx, cy, r in ((155, 100, 49), (155, 180, -49), (85, 180, 49), (85, 100, -49)):
    H.add(f'<rect class="b" x="{cx-17}" y="{cy-6}" width="34" height="12" transform="rotate({r} {cx} {cy})"/>')
H.text(120, 137, "Load cell", "r", "middle"); H.text(120, 154, "2 kg", "t", "middle")
H.box(350, 40, 150, 215); H.text(425, 128, "U10", "r", "middle"); H.text(425, 145, "HX711", "t", "middle")
H.wire((120, 60), (350, 60)); H.wire((190, 140), (300, 140), (300, 105), (350, 105)); H.wire((50, 140), (30, 140), (30, 262), (310, 262), (310, 165), (350, 165)); H.wire((120, 220), (350, 220))
for y, n in ((60, "E+"), (105, "A+"), (165, "A−"), (220, "E−")): H.text(358, y + 5, n)
for y, n in ((60, "VCC"), (175, "DT"), (205, "SCK"), (235, "GND")): H.text(492, y + 5, n, "t", "end")
H.wire((500, 60), (640, 60)); H.dot(525, 60); H.cap(525, 60, "100n"); H.dot(590, 60); H.cap(590, 60, "100µ", polar=True)
H.res_h(640, 60, "FB1 600 Ω", 50); H.wire((690, 60), (715, 60), (715, 85)); H.power(715, 85, "+3V3", down=True)
H.wire((500, 175), (560, 175)); H.tag(560, 175, "HX_DT"); H.wire((500, 205), (560, 205)); H.tag(560, 205, "HX_SCK")
H.wire((500, 235), (525, 235)); H.gnd(525, 235)
H.text(350, 280, "Chân 15 (RATE) hàn lên DVDD để đo 80 lần/giây", "n")

# ---------- 6. LCD ----------
L = Block("lcd", 740, 235)
L.box(240, 40, 150, 165); L.text(315, 108, "U6", "r", "middle"); L.text(315, 125, "BSS138", "t", "middle")
L.box(520, 40, 190, 165); L.text(625, 108, "LCD 20×4", "r", "middle"); L.text(625, 125, "PCF8574, 0x27", "t", "middle")
for y, n in ((65, "LV"), (145, "A1"), (170, "A2")): L.text(248, y + 5, n)
for y, n in ((65, "HV"), (145, "B1"), (170, "B2")): L.text(382, y + 5, n, "t", "end")
for y, n in ((65, "VCC"), (145, "SDA"), (170, "SCL"), (195, "GND")): L.text(528, y + 5, n)
L.wire((240, 65), (205, 65), (205, 48)); L.power(205, 48, "+3V3")
L.wire((390, 65), (520, 65)); L.dot(455, 65); L.wire((455, 65), (455, 48)); L.power(455, 48, "+5V")
for y, n in ((145, "SDA"), (170, "SCL")):
    L.tag(150, y, n, left=True); L.wire((150, y), (240, y)); L.wire((390, y), (520, y))
L.wire((520, 195), (490, 195)); L.gnd(490, 195); L.gnd(315, 205)

# ---------- 7. Nút ----------
B = Block("nut", 740, 235)
for i, (n, t) in enumerate((("SELECT", "S2 Chọn màu"), ("START", "S3 Bắt đầu"), ("STOP", "S4 Dừng (mềm)"))):
    x = 45 + 245 * i
    B.power(x, 38, "+3V3"); B.res_v(x, 38, "10k"); B.dot(x, 92); B.wire((x, 83), (x, 100))
    B.wire((x, 92), (x + 100, 92)); B.tag(x + 100, 92, n); B.dot(x + 65, 92); B.cap(x + 65, 92, "100n")
    B.res_v(x, 100, "1k", 42)
    B.add(f'<path class="c2" d="M{x} 148L{x-9} 180M{x-5} 164h-14M{x-19} 157v14"/><circle class="d" cx="{x}" cy="146" r="3"/><circle class="d" cx="{x}" cy="184" r="3"/>')
    B.wire((x, 142), (x, 146)); B.wire((x, 184), (x, 192)); B.gnd(x, 192); B.text(x + 14, 190, t, "r")

BLOCKS = [P, E, D, S, H, L, B]


# ---------- Kiểm tra ----------
def check():
    src = FIRMWARE.read_text()
    arr = lambda n: [int(v) for v in re.search(rf"{n}\[3\] = {{([^}}]+)}}", src)[1].split(",")]
    one = lambda n: int(re.search(rf"int {n} = (\d+)", src)[1])
    fw = {}
    for prefix, name in (("PWM", "PUMP_PIN"), ("TRIG", "TRIG_PIN"), ("ECHO", "ECHO_PIN")):
        fw |= {f"{prefix}_{c}": v for c, v in zip("CMY", arr(name))}
    fw |= {"STIR": one("STIR_PIN"), "HX_DT": one("HX711_DATA"), "HX_SCK": one("HX711_CLOCK"),
           "SELECT": one("BUTTON_SELECT"), "START": one("BUTTON_START"), "STOP": one("BUTTON_STOP"), "SDA": 21, "SCL": 22}
    assert fw == {k: v for k, v in PINS.items() if k not in NEW}, "Số chân khác firmware"
    assert len(set(PINS.values())) == len(PINS), "Hai tín hiệu trùng chân"
    outputs = [n for n in PINS if n.startswith(("PWM", "TRIG")) or n in ("STIR", "HX_SCK", "SDA", "SCL")]
    assert all(PINS[n] < 34 for n in outputs), "GPIO 34-39 chỉ làm ngõ vào"
    for net in PINS:
        assert "esp" in nets[net] and len(nets[net]) == 2, f"{net} nối ở {nets[net]}"
    assert set(nets) == set(PINS), "Có nhãn lạ"
    print(f"Đạt: {len(PINS)} tín hiệu, {len(fw)} chân khớp firmware, không có đầu dây hở")


# ---------- Tờ A3 ----------
A3_STYLE = """svg{background:#fff}text{font:13px 'DejaVu Sans',Arial,sans-serif;fill:#1b1f2a}.r{font-weight:700;fill:#8a1420}.n{fill:#444}
.w,.c,.c2,.p,.b,.g{fill:none;stroke-linejoin:round}.w{stroke:#0a7a3b;stroke-width:1.6}.d{fill:#0a7a3b}.c,.b{stroke:#8a1420;stroke-width:1.5}.c2{stroke:#8a1420;stroke-width:2.2}.b{fill:#fff8e6}
.f{fill:#8a1420}.p{stroke:#c02a1c;stroke-width:2}.pt{fill:#c02a1c;font-weight:700}.g{stroke:#1240e0;fill:#eef2ff}.gt{fill:#1240e0;font-weight:700;font-size:12px}
.h{font-size:19px;font-weight:700}.fr{fill:none;stroke:#9aa3b5}.big{font-size:24px;font-weight:700}"""

def sheet():
    W, HH = 1960, 1420
    place = [(P, 20, 20, "1. Nguồn"), (D, 20, 465, "3. Lái động cơ"), (S, 20, 1155, "4. Mức màu"),
             (E, 1180, 20, "2. ESP32"), (H, 1180, 505, "5. Cân"), (L, 1180, 835, "6. Màn hình"), (B, 1180, 1110, "7. Nút bấm")]
    out = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {HH}"><style>{A3_STYLE}</style><rect width="{W}" height="{HH}" fill="#fff"/>']
    for b, x, y, title in place:
        w = 1140 if x == 20 else 760
        out.append(f'<rect class="fr" x="{x}" y="{y}" width="{w}" height="{b.h+30}"/><text class="h" x="{x+12}" y="{y+22}">{title}</text>'
                   f'<g transform="translate({x+10} {y+28})">{"".join(b.out)}</g>')
    out.append('<text class="big" x="1182" y="1398">COLMIX, sơ đồ nguyên lý</text><text x="1590" y="1398">Bản nháp để góp ý, 26/12/2026. Chưa lắp, chưa đo.</text></svg>')
    return "".join(out)


if __name__ == "__main__":
    check()
    (HERE / "so-do-mach-a3.svg").write_text(sheet())
    page = (HERE / "trang-mau.html").read_text()
    for b in BLOCKS:
        page = page.replace(f"<!--{b.name}-->", b.svg(f"Sơ đồ nguyên lý khối {b.name}"))
    rows = "".join(f"<tr><td>IO{g}<td>{n}<td>{'chưa đọc' if n in NEW else 'khớp'}" for n, g in sorted(PINS.items(), key=lambda t: t[1]))
    (HERE / "so-do-mach.html").write_text(page.replace("<!--chan-->", rows))
