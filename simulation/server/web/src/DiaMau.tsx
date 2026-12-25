// Đĩa màu: chọn bằng chuột, ngón tay, hoặc phím mũi tên.
import { useEffect, useRef, type KeyboardEvent, type PointerEvent } from 'react';
import { colorAt, css, HUES, mixColor, NAMES, paintStyle, recipeOf, rgbOf, shift, textColor, toRatio, type Color } from './mau.ts';

const KEYS: Record<string, [number, number]> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, 1], ArrowDown: [0, -1] };

type Props = {
  color: Color;
  canUndo: boolean;
  onPick(color: Color, step: boolean): void; // step: đây là một bước hoàn tác được
  onDragEnd(before: Color): void;
  onUndo(): void;
};

export function DiaMau({ color, canUndo, onPick, onDragEnd, onUndo }: Props) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const beforeDrag = useRef(color); // kéo một lần là một bước hoàn tác, dù đi qua bao nhiêu màu
  const recipe = recipeOf(color);
  const ratioText = NAMES.map((name, i) => `${name} ${recipe[i]}%`).join(' · ');

  // Tô từng điểm ảnh, chỉ một lần lúc mở trang
  useEffect(() => {
    const size = canvas.current!.width;
    const context = canvas.current!.getContext('2d')!;
    const image = context.createImageData(size, size);
    for (let y = 0; y < size; y++) {
      for (let x = 0; x < size; x++) {
        const here = colorAt((x / size) * 2 - 1, (y / size) * 2 - 1);
        image.data.set([...mixColor(toRatio(here)), 255], (y * size + x) * 4);
      }
    }
    context.putImageData(image, 0, 0);
  }, []);

  function pick(event: PointerEvent<HTMLDivElement>) {
    const box = event.currentTarget.getBoundingClientRect();
    onPick(colorAt(((event.clientX - box.left) / box.width) * 2 - 1, ((event.clientY - box.top) / box.height) * 2 - 1), false);
  }
  function onKeyDown(event: KeyboardEvent) {
    const step = KEYS[event.key];
    if (!step) return;
    event.preventDefault();
    onPick(shift(color, ...step), true);
  }

  // Tông đi vòng nên ô đang chọn luôn ở giữa. Độ rực gần hai đầu thì khung chọn dịch đi, để dải luôn đủ 5 ô
  const up = Math.round((1 - color.vivid) * 7); // còn tăng được mấy bước
  const down = Math.round(color.vivid * 7);
  const first = Math.max(-down, Math.min(-2, up - 4));
  const chips = (start: number, toNext: (step: number) => Color) => (
    <div className="chips">
      {[0, 1, 2, 3, 4].map((i) => {
        const step = start + i;
        return (
          <button
            key={i}
            type="button"
            tabIndex={-1} // bàn phím dùng mũi tên trên đĩa màu, khỏi Tab qua 10 ô
            aria-hidden="true"
            className={step === 0 ? 'chosen' : ''}
            style={{ background: css(rgbOf(step === 0 ? color : toNext(step))) }}
            onClick={() => step !== 0 && onPick(toNext(step), true)}
          />
        );
      })}
    </div>
  );

  const angle = (color.hue / 3) * Math.PI;
  return (
    <div id="picker">
      <div id="top">
        <div
          id="disc"
          tabIndex={0}
          role="application"
          aria-label={`Đĩa màu. Mũi tên trái phải đổi tông, lên xuống đổi độ rực. ${ratioText}`}
          onPointerDown={(event) => {
            event.currentTarget.setPointerCapture(event.pointerId); // kéo ra ngoài vẫn theo dõi được
            beforeDrag.current = color;
            pick(event);
          }}
          onPointerMove={(event) => event.buttons && pick(event)}
          onLostPointerCapture={() => onDragEnd(beforeDrag.current)}
          onKeyDown={onKeyDown}
        >
          <canvas id="palette" ref={canvas} width="270" height="270" />
          <div
            id="marker"
            style={{
              left: `${50 + 50 * color.vivid * Math.sin(angle)}%`,
              top: `${50 - 50 * color.vivid * Math.cos(angle)}%`,
              background: css(rgbOf(color)),
            }}
          />
        </div>
        <div id="side">
          <div id="now" style={paintStyle(rgbOf(color))}>{color.name ?? 'Đang chọn'}</div>
          <button type="button" id="undo" disabled={!canUndo} onClick={onUndo}>Hoàn tác</button>
        </div>
      </div>
      {color.vivid < 0.05 ? (
        <p id="greyNote">Đây là xám. Kéo ra phía nào thì màu ngả về phía đó.</p>
      ) : (
        <div id="tune" style={{ '--mark': textColor(rgbOf(color)) } as React.CSSProperties}>
          <div className="row">
            <span>Ngả {HUES[(Math.ceil(color.hue) + 5) % 6].name}</span>
            <span>Ngả {HUES[(Math.floor(color.hue) + 1) % 6].name}</span>
            {chips(-2, (step) => shift(color, step, 0))}
          </div>
          <div className="row">
            <span>Xỉn hơn</span>
            <span>Rực hơn</span>
            {chips(first, (step) => shift(color, 0, step))}
          </div>
        </div>
      )}
      <p id="ratio" aria-live="polite">{ratioText}</p>
    </div>
  );
}
