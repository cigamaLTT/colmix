// Biểu đồ khối lượng trong khay theo thời gian của một mẻ.
import { useEffect, useRef, useState, type PointerEvent } from 'react';
import type { Point } from './may.ts';
import { css, oneDigit, PAINTS } from './mau.ts';

const LEFT = 40;
const TOP = 14;
const BOTTOM = 170;

export function BieuDo({ points, goal }: { points: Point[]; goal: number }) {
  const box = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(400);
  const [hover, setHover] = useState<Point | null>(null);
  useEffect(() => {
    const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width));
    observer.observe(box.current!);
    return () => observer.disconnect();
  }, []);

  // Rê chuột hoặc chạm vào thì hiện số gam lúc đó
  function show(event: PointerEvent<SVGSVGElement>) {
    if (points.length === 0) return;
    const x = event.clientX - event.currentTarget.getBoundingClientRect().left;
    const distance = (p: Point) => Math.abs(toX(p.time) - x);
    setHover(points.reduce((a, b) => (distance(b) < distance(a) ? b : a)));
  }

  const right = width - 12;
  const maxTime = Math.max(30, points.at(-1)?.time ?? 0);
  const maxGram = Math.max(50, goal, ...points.map((p) => p.gram)) * 1.15;
  const toX = (time: number) => LEFT + (time / maxTime) * (right - LEFT);
  const toY = (gram: number) => BOTTOM - (gram / maxGram) * (BOTTOM - TOP);
  const step = maxGram > 200 ? 100 : maxGram > 80 ? 50 : 20;
  const grams = Array.from({ length: Math.ceil(maxGram / step) }, (_, i) => i * step);

  return (
    <div id="chartBox" ref={box}>
      <svg
        id="chart"
        role="img"
        aria-label={`Khối lượng trong khay, mục tiêu ${Math.round(goal)} g`}
        onPointerDown={show}
        onPointerMove={show}
        onPointerLeave={() => setHover(null)}
      >
        {grams.map((gram) => (
          <g key={gram}>
            <line className="grid" x1={LEFT} x2={right} y1={toY(gram)} y2={toY(gram)} />
            <text x={LEFT - 8} y={toY(gram) + 5} textAnchor="end">{gram}</text>
          </g>
        ))}
        {[0, 1, 2, 3].map((i) => (
          <text key={i} x={toX((maxTime * i) / 3)} y={BOTTOM + 22} textAnchor={i === 3 ? 'end' : 'middle'}>
            {Math.round((maxTime * i) / 3)} s
          </text>
        ))}
        {/* Tô phần dưới đường theo màu đang bơm lúc đó, xám là lúc chờ cân hoặc khuấy */}
        {points.slice(1).map((b, i) => (
          <path
            key={i}
            fill={b.color >= 0 ? css(PAINTS[b.color]) : '#979795'}
            d={`M${toX(points[i].time)} ${BOTTOM}V${toY(points[i].gram)}L${toX(b.time) + 0.5} ${toY(b.gram)}V${BOTTOM}Z`}
          />
        ))}
        {points.length > 0 && (
          <>
            <line className="goal" x1={LEFT} x2={right} y1={toY(goal)} y2={toY(goal)} />
            <text x={LEFT + 6} y={toY(goal) - 6}>cần {goal.toFixed(0)} g</text>
            <polyline className="curve" points={points.map((p) => `${toX(p.time)},${toY(p.gram)}`).join(' ')} />
          </>
        )}
        {hover && <line id="cross" x1={toX(hover.time)} x2={toX(hover.time)} y1={TOP} y2={BOTTOM} />}
      </svg>
      {hover && (
        <div id="tip" style={{ left: Math.min(toX(hover.time) + 8, width - 130) }}>
          {oneDigit(hover.gram)} g lúc {hover.time.toFixed(0)} s
        </div>
      )}
    </div>
  );
}
