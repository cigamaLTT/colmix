#!/usr/bin/env python3
"""Đổi slides.pdf thành slides.pptx: hình làm nền, chữ là hộp chữ thật sửa được, công thức toán giữ dạng hình.
Trang có khung video (tham số --video) thì đặt video vào đúng chỗ đó.
Chạy từ thư mục gốc: python3 slides/ky-thuat/ra-pptx.py [--video demo.mp4]
Cần: poppler (kèm gi), ghostscript, python-pptx, Pillow, font Liberation (cùng độ rộng với Arial)."""
import argparse, os, re, subprocess, tempfile
import gi
gi.require_version('Poppler', '0.18')
from gi.repository import Poppler
from PIL import Image, ImageFont
from pptx import Presentation
from pptx.dml.color import RGBColor
from pptx.enum.text import MSO_ANCHOR, PP_ALIGN
from pptx.oxml.ns import qn
from pptx.util import Emu, Pt

HERE = os.path.dirname(os.path.abspath(__file__))
SCALE = 960 / 453.54            # 1 pt trong PDF (trang 16 cm) bằng bấy nhiêu pt trên slide 13,333 inch
ZOOM = 5                        # điểm ảnh cho mỗi pt của ảnh nền
BASE = 0.80                     # đường chân chữ nằm ở 80% chiều cao ô chữ mà poppler trả về
FONTS = '/usr/share/fonts/liberation/Liberation'
SIMPLE = set('/−×→↔·')          # ký hiệu toán mà Arial có, để lẫn trong câu thường
VIDEO = (0.8, -1.3, 10.9, 6.13)  # khung video trên trang demo, cm, giống trong slides.tex

_cache = {}
def measure(text, bold, italic, mono):
    name = ('Mono' if mono else 'Sans') + '-' + ({(0, 0): 'Regular', (1, 0): 'Bold', (0, 1): 'Italic', (1, 1): 'BoldItalic'}[(bold, italic)])
    font = _cache.setdefault(name, ImageFont.truetype(FONTS + name + '.ttf', 1000))
    return font.getlength(text) / 1000

def read_chars(page):
    text, (_, rects) = page.get_text(), page.get_text_layout()
    out = []
    for a in page.get_text_attributes():
        font = a.font_name.split('+')[-1]
        color = tuple(v >> 8 for v in (a.color.red, a.color.green, a.color.blue))
        for i in range(a.start_index, min(a.end_index + 1, len(text))):
            r = rects[i]
            if text[i] == '\n' or r.x2 - r.x1 < 0.05:
                continue
            tall = (r.y2 - r.y1) / a.font_size
            math = font.startswith(('CM', 'LMRoman')) and text[i] not in SIMPLE and text[i] != ' '
            turned = font.startswith('LM') and abs(tall - 1) > 0.04  # chữ nghiêng hay xoay
            wide = not math and (text[i].isdigit() or text[i].islower() and text[i] not in 'mw') and r.x2 - r.x1 > 0.8 * a.font_size  # ô nuốt luôn dấu cách phía sau
            out.append(dict(c=text[i], x1=r.x1, x2=r.x1 + 0.55 * a.font_size if wide else r.x2, y1=r.y1, y2=r.y2, size=a.font_size, color=color, bold='Bold' in font,
                            italic='Oblique' in font, mono='Mono' in font, odd=math or turned, cm=font.startswith('CM'), big=font.startswith('CMEX')))
    for c in out:  # ký hiệu CM có ô cao thấp khác nhau, lấy đường chân theo tâm
        c['base'] = c['y1'] + BASE * c['size'] if not c['cm'] else (c['y1'] + c['y2']) / 2 + 0.3 * c['size']
    return out

def lines_of(chars):
    """Gom chữ cái thành từng dòng: cùng đường chân, sát nhau."""
    lines = []
    for c in sorted(chars, key=lambda c: (c['x1'])):
        best = None
        for l in lines:
            p = l[-1]
            if abs(p['base'] - c['base']) < 0.28 * max(p['size'], c['size']) and -0.4 * c['size'] < c['x1'] - p['x2'] < 0.75 * c['size']:
                if p['color'] != c['color'] and (255, 255, 255) in (p['color'], c['color']):
                    continue  # số trong vòng tròn và chữ bên cạnh là hai hộp khác nhau
                if best is None or abs(best[-1]['base'] - c['base']) > abs(p['base'] - c['base']):
                    best = l
        best.append(c) if best is not None else lines.append([c])
    for l in lines:
        while l and l[-1]['c'] == ' ':
            l.pop()
        while l and l[0]['c'] == ' ':
            l.pop(0)
    return [l for l in lines if l]

def box(l):
    return min(c['x1'] for c in l), min(c['y1'] for c in l), max(c['x2'] for c in l), max(c['y2'] for c in l)

def reach(l):
    """Vùng thật của dòng công thức. Ngoặc và dấu tổng cỡ lớn (CMEX) vẽ tràn ra ngoài ô chữ."""
    x1, y1, x2, y2 = box(l)
    more = max((1.3 * c['size'] for c in l if c['big']), default=0)
    return x1, y1 - more, x2, y2 + more

def split_math(lines):
    """Dòng có công thức, và những dòng dính liền với nó, giữ dạng hình."""
    odd = [any(c['odd'] for c in l) or max(c['size'] for c in l) > 1.2 * min(c['size'] for c in l) for l in lines]
    bullets = [len(l) == 1 and l[0]['cm'] for l in lines]
    changed = True
    while changed:
        changed = False
        for i, a in enumerate(lines):
            if not odd[i] or bullets[i]:
                continue
            ax1, ay1, ax2, ay2 = reach(a)
            for j, b in enumerate(lines):
                if odd[j] or bullets[j]:
                    continue
                bx1, by1, bx2, by2 = box(b)
                if bx1 < ax2 + 3 and bx2 > ax1 - 3 and by1 < ay2 - 1 and by2 > ay1 + 1:
                    odd[j] = changed = True
    return [l for l, o in zip(lines, odd) if not o], [l for l, o in zip(lines, odd) if o]

def blocks_of(lines):
    """Gộp các dòng liền nhau của cùng một đoạn vào một hộp chữ."""
    lines = sorted(lines, key=lambda l: (l[0]['base'], l[0]['x1']))
    blocks = []
    for l in lines:
        x1, _, x2, _ = box(l)
        for b in blocks:
            p = b['lines'][-1]
            px1, _, px2, _ = box(p)
            pitch = l[0]['base'] - p[0]['base']
            same = abs(p[0]['size'] - l[0]['size']) < 0.2 and p[-1]['color'] == l[0]['color'] and 0.9 < pitch / l[0]['size'] < 1.48
            if not same or (len(b['lines']) > 1 and abs(b['pitch'] - pitch) > 0.5):
                continue
            left, center = abs(px1 - x1) < 0.8, abs((px1 + px2) - (x1 + x2)) < 2.4
            align = 'l' if left and b['align'] in ('', 'l') else 'c' if center and b['align'] in ('', 'c') else None
            if align:
                b['lines'].append(l); b['align'] = align; b['pitch'] = pitch
                break
        else:
            blocks.append(dict(lines=[l], align='', pitch=0))
    return blocks

def with_spaces(l):
    """Chèn dấu cách ở chỗ hở mà PDF không ghi ký tự cách."""
    out = [l[0]]
    for c in l[1:]:
        p = out[-1]
        if c['c'] != ' ' and p['c'] != ' ' and c['x1'] - p['x2'] > 0.17 * c['size']:
            out.append({**p, 'c': ' ', 'x1': p['x2'], 'x2': c['x1']})
        out.append(c)
    return out

def runs_of(l):
    runs = []
    for c in l:
        key = (c['bold'], c['italic'], c['mono'], c['color'])
        if runs and (runs[-1][0] == key or c['c'] == ' '):
            runs[-1][1].append(c['c'])
        else:
            runs.append([key, [c['c']]])
    return [(k, ''.join(t)) for k, t in runs]

def fill(frame, block, scale=SCALE):
    lines = [with_spaces(l) for l in block['lines']]
    size = lines[0][0]['size']
    widths = [(box(l)[2] - box(l)[0], sum(measure(t, k[0], k[1], k[2]) for k, t in runs_of(l)) * size) for l in lines]
    fit = min(1.0, max(0.88, min(a / b for a, b in widths)))
    points = round(size * fit * scale * 2) / 2
    frame.word_wrap = False
    frame.margin_left = frame.margin_right = frame.margin_top = frame.margin_bottom = 0
    frame.vertical_anchor = MSO_ANCHOR.TOP
    p = frame.paragraphs[0]
    p.alignment = PP_ALIGN.CENTER if block['align'] == 'c' else PP_ALIGN.LEFT
    if len(lines) > 1:
        p.line_spacing = Pt(round(block['pitch'] * scale, 1))
    for i, l in enumerate(lines):
        if i:
            p.add_line_break()
        chars = len(l)
        spare = (widths[i][0] * scale - widths[i][1] / size * points) / max(1, chars)  # dồn hay giãn chữ cho đúng độ rộng gốc
        for key, text in runs_of(l):
            r = p.add_run(); r.text = text; f = r.font
            f.name, f.size, f.bold, f.italic, f.color.rgb = 'Courier New' if key[2] else 'Arial', Pt(points), key[0], key[1], RGBColor(*key[3])
            if chars > 2 and abs(spare) > 0.02:
                r._r.get_or_add_rPr().set('spc', str(round(max(-1.2, min(1.2, spare)) * 100)))
    return points

def main():
    args = argparse.ArgumentParser(); args.add_argument('--video')
    args = args.parse_args()
    pdf = os.path.join(HERE, 'slides.pdf')
    doc = Poppler.Document.new_from_file('file://' + pdf, None)
    prs = Presentation(); prs.slide_width, prs.slide_height = Emu(12192000), Emu(6858000)
    prs.core_properties.title, prs.core_properties.author = 'COLMIX: báo cáo kỹ thuật', 'Nhóm TankSchordinger'
    layout = prs.slide_layouts[5]  # chỉ có tiêu đề
    emu = lambda pt: Emu(int(pt * SCALE * 12700))
    with tempfile.TemporaryDirectory() as tmp:
        bare = os.path.join(tmp, 'k.pdf')
        subprocess.run(['gs', '-q', '-dNOPAUSE', '-dBATCH', '-sDEVICE=pdfwrite', '-dFILTERTEXT', '-dDownsampleColorImages=false', '-dAutoFilterColorImages=false',
                        '-dColorImageFilter=/FlateEncode', '-o', bare, pdf], check=True)
        jobs = [subprocess.Popen(['pdftoppm', '-r', str(72 * ZOOM), '-png', f, os.path.join(tmp, n)], stderr=subprocess.DEVNULL) for f, n in ((pdf, 'du'), (bare, 'nen'))]
        for j in jobs:
            j.wait()
        for n in range(doc.get_n_pages()):
            texts, images = split_math(lines_of(read_chars(doc.get_page(n))))
            back = Image.open(os.path.join(tmp, f'nen-{n + 1:02}.png')).convert('RGB'); full = Image.open(os.path.join(tmp, f'du-{n + 1:02}.png')).convert('RGB')
            for l in images:  # vá phần công thức từ ảnh đủ chữ vào nền
                x1, y1, x2, y2 = reach(l)
                area = tuple(int(v * ZOOM) for v in (x1 - 2, y1 - 2, x2 + 2, y2 + 2))
                back.paste(full.crop(area), area[:2])
            path = os.path.join(tmp, f's{n + 1}.png'); back.save(path, compress_level=6)
            slide = prs.slides.add_slide(layout)
            pic = slide.shapes.add_picture(path, 0, 0, prs.slide_width, prs.slide_height); pic.name = 'Nền'
            slide.shapes._spTree.remove(pic._element); slide.shapes._spTree.insert(2, pic._element)
            title = slide.shapes.title; named = False
            for b in sorted(blocks_of(texts), key=lambda b: (b['lines'][0][0]['base'], b['lines'][0][0]['x1'])):
                x1 = min(box(l)[0] for l in b['lines']); x2 = max(box(l)[2] for l in b['lines'])
                first = b['lines'][0][0]
                head = not named and (first['y1'] < 4 and x1 < 60 or (n == 0 and first['size'] > 17) or 'Cảm ơn' in ''.join(c['c'] for c in b['lines'][0]))
                shape = title if head else slide.shapes.add_textbox(0, 0, 0, 0)
                named = named or head
                points = fill(shape.text_frame, b)
                pitch = b['pitch'] * SCALE if len(b['lines']) > 1 else 1.149 * points
                up = (0.905 * points if len(b['lines']) == 1 else 0.905 * points + (pitch - 1.149 * points) * 0.8)  # từ mép trên hộp tới đường chân dòng đầu
                shape.left, shape.width = emu(x1), emu(x2 - x1 + 1)
                if head:  # khung tiêu đề rộng hết chỗ trống để không tự xuống dòng
                    shape.width = emu(400 - x1)
                shape.top, shape.height = Emu(int((first['base'] * SCALE - up) * 12700)), Emu(int(pitch * len(b['lines']) * 12700))
            if not named:
                title._element.getparent().remove(title._element)
            if args.video and doc.get_page(n).get_text().startswith('Demo:'):
                x, y, w, h = (Emu(int(abs(v) * 12192000 / 16)) for v in VIDEO)
                poster = os.path.join(tmp, 'anh-bia.jpg')
                full.crop(tuple(int(v * full.width / 16) for v in (VIDEO[0], -VIDEO[1], VIDEO[0] + VIDEO[2], -VIDEO[1] + VIDEO[3]))).save(poster, quality=93)
                movie = slide.shapes.add_movie(args.video, x, y, w, h, poster_frame_image=poster, mime_type='video/mp4'); movie.name = 'Video demo'
        out = os.path.join(HERE, 'slides.pptx'); prs.save(out)
        print(out, os.path.getsize(out) // 1024, 'KB')

main()
