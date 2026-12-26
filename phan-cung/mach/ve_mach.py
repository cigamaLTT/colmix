"""Vẽ sơ đồ mạch COLMIX: tạo so-do-mach.html (trang đọc) và so-do-mach-a3.svg (một tờ A3).

Chạy: python3 ve_mach.py
Script dừng nếu trùng chân, số chân khác firmware, hoặc có tín hiệu chỉ nối một đầu.
"""
from collections import defaultdict
from html import escape
from pathlib import Path
import re

HERE = Path(__file__).parent
FIRMWARE = HERE / "../../simulation/esp32/sketch.ino"
TEST = HERE / "../tests/thu_mach/thu_mach.ino"
NANO_FIRMWARE = HERE / "../../simulation/nano/nano.ino"

# Nano chỉ đọc cảm biến. Chân cảm biến theo cách nối của nhóm.
NANO = {
    "NANO_TX": "D10", "HX_DT": "D2", "HX_SCK": "D3",
    "ECHO_C": "D4", "TRIG_C": "D5", "ECHO_M": "D6", "TRIG_M": "D7", "ECHO_Y": "D8", "TRIG_Y": "D9",
}
# ESP32 lái động cơ và lo mạng. Chân bơm, khuấy giữ như firmware hiện tại.
ESP = {"ESP_RX": 16, "PWM_C": 25, "PWM_M": 32, "PWM_Y": 33, "STIR": 27, "nSLEEP": 26, "nFAULT": 13}
# Đầu kia của mỗi dây, để cắm theo bảng
TO = {
    "NANO_TX": "ESP32 IO16, qua 1k và 2k", "HX_DT": "HX711 DT", "HX_SCK": "HX711 SCK",
    "TRIG_C": "Siêu âm 1 (C) TRIG", "ECHO_C": "Siêu âm 1 (C) ECHO", "TRIG_M": "Siêu âm 2 (M) TRIG",
    "ECHO_M": "Siêu âm 2 (M) ECHO", "TRIG_Y": "Siêu âm 3 (Y) TRIG", "ECHO_Y": "Siêu âm 3 (Y) ECHO",
    "ESP_RX": "Nano D10, qua 1k và 2k",
    "PWM_C": "Driver 1 IN1, bơm C", "STIR": "Driver 1 IN3, khuấy", "PWM_M": "Driver 2 IN1, bơm M", "PWM_Y": "Driver 2 IN3, bơm Y",
    "nSLEEP": "EEP của cả hai driver", "nFAULT": "ULT của cả hai driver",
}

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
P = Block("nguon", 1120, 390)
P.box(20, 55, 70, 70, "J1", "12 V 3 A")
P.wire((90, 80), (118, 80)); P.wire((90, 108), (105, 108), (105, 125)); P.gnd(105, 125)
P.add('<rect class="b" x="118" y="73" width="39" height="14"/><path class="c" d="M118 80h39"/>'); P.text(137, 64, "F1 3 A", "t", "middle")
P.wire((157, 80), (360, 80)); P.power(230, 80, "+12V"); P.dot(230, 80); P.dot(300, 80); P.wire((300, 80), (300, 250), (360, 250))
P.box(360, 45, 150, 75, "U4 XL4016", "chỉnh 9,0 V"); P.gnd(435, 120)
P.wire((510, 80), (680, 80)); P.power(680, 80, "VM (9 V)"); P.text(696, 84, "tới U2, U3")
P.box(360, 215, 150, 75, "U5 buck", "5,0 V, từ 2 A"); P.gnd(435, 290)
P.wire((510, 250), (680, 250)); P.dot(570, 250); P.power(570, 250, "+5V")
P.dot(640, 250); P.wire((640, 250), (640, 320), (680, 320))
for y, jp, n in ((250, "JP1", "chân 5V của ESP32"), (320, "JP2", "chân 5V của Nano")):
    P.add(f'<path class="c2" d="M680 {y}a22 22 0 0 1 44 0"/>'); P.dot(680, y); P.dot(724, y)
    P.text(702, y + 18, jp, "r", "middle"); P.wire((724, y), (780, y)); P.text(790, y + 5, n)
P.text(20, 375, "JP1, JP2 là dây cắm rút được: cắm USB vào board nào thì rút dây 5 V của board đó trước.", "n")

# ---------- 2. Nano ----------
def board(b, h, ref, l1, l2, left, right, name, jumper):
    b.box(230, 20, 240, h, ref, l1); b.text(350, 20 + h / 2 + 33, l2, "t", "middle")
    for i, n in enumerate(left):
        y = 50 + i * 30
        b.wire((180, y), (230, y)); b.tag(180, y, n, left=True); b.text(238, y + 5, name(n))
    for i, n in enumerate(right):
        y = 50 + i * 30
        b.wire((470, y), (520, y)); b.tag(520, y, n); b.text(462, y + 5, name(n), "t", "end")
    y = h - 15
    b.wire((230, y), (150, y)); b.power(150, y, f"+5V qua {jumper}"); b.text(238, y + 5, "5V")
    b.wire((470, y), (550, y)); b.gnd(550, y); b.text(462, y + 5, "GND", "t", "end")

N = Block("nano", 700, 265)
board(N, 230, "U1", "Arduino Nano 5 V", "chỉ đọc cảm biến", ["HX_DT", "ECHO_C", "ECHO_M", "ECHO_Y"],
      ["HX_SCK", "TRIG_C", "TRIG_M", "TRIG_Y", "NANO_TX"], lambda n: NANO[n], "JP2")

# ---------- 3. Lái động cơ ----------
D = Block("lai", 1120, 560)
def driver(y0, ref, a, b):
    D.box(420, y0 + 45, 180, 215, ref, "DRV8833")
    D.wire((510, y0 + 45), (510, y0 + 25)); D.power(510, y0 + 25, "VM (9 V)")
    D.text(510, y0 + 62, "VCC", "t", "middle"); D.text(510, y0 + 254, "GND", "t", "middle"); D.gnd(510, y0 + 260)
    for k, (net, mref, mval) in enumerate((a, b)):
        y = y0 + 75 + 72 * k
        D.tag(190, y, net, left=True); D.wire((190, y), (420, y))
        D.wire((420, y + 25), (370, y + 25)); D.gnd(370, y + 25)
        for d, w in ((0, "IN"), (25, "IN")): D.text(428, y + d + 5, f"{w}{2*k+1+(d>0)}")
        for d in (0, 44): D.text(592, y + d + 5, f"OUT{2*k+1+(d>0)}", "t", "end")
        D.wire((600, y), (860, y), (860, y + 5)); D.wire((600, y + 44), (860, y + 44), (860, y + 39))
        D.motor(860, y + 22, mref, mval)
    for dy, net, pin in ((216, "nSLEEP", "EEP"), (242, "nFAULT", "ULT")):
        D.tag(190, y0 + dy, net, left=True); D.wire((190, y0 + dy), (420, y0 + dy)); D.text(428, y0 + dy + 5, pin)
driver(0, "U2", ("PWM_C", "M1", "bơm C, xanh lơ"), ("STIR", "M4", "khuấy, chỉ bật và tắt"))
driver(280, "U3", ("PWM_M", "M2", "bơm M, hồng"), ("PWM_Y", "M3", "bơm Y, vàng"))

# ---------- 4. Mức màu ----------
S = Block("muc", 1120, 190)
for i, c in enumerate("CMY"):
    x = 20 + 375 * i
    S.box(x, 40, 120, 125); S.text(x + 10, 61, f"U{6+i}", "r"); S.text(x + 10, 157, "HC-SR04")
    for y, n in ((65, "VCC"), (90, "TRIG"), (117, "ECHO"), (145, "GND")):
        S.text(x + 112, y + 5, n, "t", "end")
    S.wire((x + 120, 65), (x + 145, 65), (x + 145, 40)); S.power(x + 145, 40, "+5V")
    for y, n in ((90, "TRIG"), (117, "ECHO")):
        S.wire((x + 120, y), (x + 200, y)); S.tag(x + 200, y, f"{n}_{c}")
    S.wire((x + 120, 145), (x + 145, 145)); S.gnd(x + 145, 145)

# ---------- 5. Cân ----------
H = Block("can", 740, 285)
H.add('<path class="w" d="M120 60L190 140L120 220L50 140Z"/>')
for cx, cy, r in ((155, 100, 49), (155, 180, -49), (85, 180, 49), (85, 100, -49)):
    H.add(f'<rect class="b" x="{cx-17}" y="{cy-6}" width="34" height="12" transform="rotate({r} {cx} {cy})"/>')
H.text(120, 137, "Load cell", "r", "middle"); H.text(120, 154, "2 kg", "t", "middle")
H.box(350, 40, 150, 215, "U9", "module HX711")
H.wire((120, 60), (350, 60)); H.wire((190, 140), (300, 140), (300, 105), (350, 105)); H.wire((50, 140), (30, 140), (30, 262), (310, 262), (310, 185), (350, 185)); H.wire((120, 220), (350, 220))
for y, n in ((60, "E+"), (105, "A+"), (185, "A−"), (220, "E−")): H.text(358, y + 5, n)
for y, n in ((60, "VCC"), (105, "DT"), (185, "SCK"), (225, "GND")): H.text(492, y + 5, n, "t", "end")
H.wire((500, 60), (560, 60)); H.power(560, 60, "+5V")
for y, n in ((105, "HX_DT"), (185, "HX_SCK")): H.wire((500, y), (560, y)); H.tag(560, y, n)
H.wire((500, 225), (560, 225)); H.gnd(560, 225)

# ---------- 6. ESP32 ----------
E = Block("esp", 700, 265)
board(E, 230, "U10", "ESP32 devkit", "động cơ, Wi-Fi, server", ["ESP_RX", "nFAULT"],
      ["PWM_C", "PWM_M", "PWM_Y", "STIR", "nSLEEP"], lambda n: f"IO{ESP[n]}", "JP1")

# ---------- 7. Nối hai board ----------
L = Block("noi", 740, 130)
L.tag(170, 50, "NANO_TX", left=True); L.wire((170, 50), (250, 50)); L.res_h(250, 50, "R1 1k"); L.wire((300, 50), (450, 50)); L.tag(450, 50, "ESP_RX")
L.dot(360, 50); L.res_v(360, 50, "R2 2k"); L.gnd(360, 95); L.text(560, 55, "5 V còn 3,3 V", "n")

BLOCKS = [P, N, D, S, H, E, L]


# ---------- Kiểm tra ----------
def check():
    src = FIRMWARE.read_text()
    nano = NANO_FIRMWARE.read_text()
    one = lambda text, name: int(re.search(rf"\b{name} = (\d+)", text)[1])
    three = lambda text, name: [int(v) for v in re.search(rf"\b{name}\[3\] = {{([^}}]+)}}", text)[1].split(",")]
    for name, text in (("firmware ESP32", src), ("bài thử mạch", TEST.read_text())):
        esp = dict(zip(("PWM_C", "PWM_M", "PWM_Y"), three(text, "PUMP_PIN")))
        esp |= {"STIR": one(text, "STIR_PIN"), "nSLEEP": one(text, "DRIVER_SLEEP"), "nFAULT": one(text, "DRIVER_FAULT"), "ESP_RX": one(text, "NANO_RX")}
        assert esp == ESP, f"Số chân khác {name}"
    pins = {"NANO_TX": int(re.search(r"toEsp32\(\d+, (\d+)\)", nano)[1]), "HX_DT": one(nano, "HX711_DATA"), "HX_SCK": one(nano, "HX711_CLOCK")}
    for kind in ("TRIG", "ECHO"):
        pins |= {f"{kind}_{c}": v for c, v in zip("CMY", three(nano, f"{kind}_PIN"))}
    assert {n: f"D{v}" for n, v in pins.items()} == NANO, "Số chân khác firmware Nano"
    for pins in (NANO, ESP):
        assert len(set(pins.values())) == len(pins), "Hai tín hiệu trùng chân"
    assert set(TO) == set(NANO) | set(ESP)
    assert not {"A6", "A7"} & set(NANO.values()), "A6, A7 chỉ đọc analog"
    for net in NANO | ESP:
        where = nets[net] - {"nano", "esp"}
        assert len(where) == 1 and nets[net] - where == {"nano" if net in NANO else "esp"}, f"{net} nối ở {nets[net]}"
    assert set(nets) == set(NANO) | set(ESP), "Có nhãn lạ"
    print(f"Đạt: Nano {len(NANO)} chân, ESP32 {len(ESP)} chân, không trùng, không có đầu dây hở")


# ---------- Tờ A3 ----------
A3_STYLE = """svg{background:#fff}text{font:13px 'DejaVu Sans',Arial,sans-serif;fill:#1b1f2a}.r{font-weight:700;fill:#8a1420}.n{fill:#444}
.w,.c,.c2,.p,.b,.g{fill:none;stroke-linejoin:round}.w{stroke:#0a7a3b;stroke-width:1.6}.d{fill:#0a7a3b}.c,.b{stroke:#8a1420;stroke-width:1.5}.c2{stroke:#8a1420;stroke-width:2.2}.b{fill:#fff8e6}
.f{fill:#8a1420}.p{stroke:#c02a1c;stroke-width:2}.pt{fill:#c02a1c;font-weight:700}.g{stroke:#1240e0;fill:#eef2ff}.gt{fill:#1240e0;font-weight:700;font-size:12px}
.h{font-size:19px;font-weight:700}.fr{fill:none;stroke:#9aa3b5}.big{font-size:24px;font-weight:700}"""

def sheet():
    W, HH = 1960, 1320
    place = [(P, 20, 20, "1. Nguồn"), (D, 20, 450, "3. Lái động cơ"), (S, 20, 1050, "4. Mức màu"),
             (N, 1180, 20, "2. Nano"), (H, 1180, 325, "5. Cân"), (E, 1180, 650, "6. ESP32"), (L, 1180, 955, "7. Nối hai board")]
    out = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {HH}"><style>{A3_STYLE}</style><rect width="{W}" height="{HH}" fill="#fff"/>']
    for b, x, y, title in place:
        w = 1140 if x == 20 else 760
        out.append(f'<rect class="fr" x="{x}" y="{y}" width="{w}" height="{b.h+30}"/><text class="h" x="{x+12}" y="{y+22}">{title}</text>'
                   f'<g transform="translate({x+10} {y+28})">{"".join(b.out)}</g>')
    out.append('<text class="big" x="1182" y="1270">COLMIX, sơ đồ nguyên lý</text><text x="1535" y="1270">Bản nháp để góp ý, 26/12/2026, bản hai board. Chưa lắp, chưa đo.</text></svg>')
    return "".join(out)


if __name__ == "__main__":
    check()
    (HERE / "so-do-mach-a3.svg").write_text(sheet())
    page = (HERE / "trang-mau.html").read_text()
    for b in BLOCKS:
        page = page.replace(f"<!--{b.name}-->", b.svg(f"Sơ đồ nguyên lý khối {b.name}"))
    for key, pins in (("chan-nano", NANO), ("chan-esp", {n: f"IO{g}" for n, g in ESP.items()})):
        page = page.replace(f"<!--{key}-->", "".join(f"<tr><td>{g}<td>{TO[n]}<td>{n}" for n, g in pins.items()))
    assert "<!--" not in page, "Còn chỗ chưa điền"
    (HERE / "so-do-mach.html").write_text(page)
