// Hình 3D của máy và các nút thay tay người. Phần vẽ nằm trong may-hinh.js.
import { useEffect, useRef, useState } from 'react';
import type { createMachine } from './may-hinh.js';
import type { Machine } from './may.ts';
import { PUMP_STATES } from './chu.ts';
import { mixColor, NAMES, oneDigit, sum } from './mau.ts';

type Props = {
  machine: Machine;
  onTray(step: 'lift' | 'pour' | 'place'): void;
};

export function MayHinh({ machine, onTray }: Props) {
  const view = useRef<HTMLDivElement>(null);
  const drawing = useRef<ReturnType<typeof createMachine>>(null);
  const [ready, setReady] = useState(false);
  const [broken, setBroken] = useState(false);
  const [xray, setXray] = useState(true);
  const [full, setFull] = useState(false);
  const [paint, setPaint] = useState(0); // gam màu trong khay. Khay ở ngoài thì cân không thấy, giữ số cuối cùng
  const { status, online, lastRise, config } = machine;
  const byHand = online && config?.simulated; // máy thật thì người tự nhấc khay
  const away = status?.tray === 'MISSING';

  // Tải phần 3D riêng: máy yếu không vẽ được thì phần pha màu vẫn dùng được
  useEffect(() => {
    let closed = false;
    import('./may-hinh.js')
      .then(({ createMachine }) => {
        if (closed) return;
        drawing.current = createMachine(view.current!);
        setReady(true);
      })
      .catch(() => setBroken(true));
    const onFull = () => setFull(document.fullscreenElement !== null);
    document.addEventListener('fullscreenchange', onFull);
    return () => {
      closed = true;
      document.removeEventListener('fullscreenchange', onFull);
      drawing.current?.dispose();
      drawing.current = null;
    };
  }, []);

  useEffect(() => drawing.current?.setXray(xray), [xray, ready]);

  useEffect(() => {
    if (status && status.tray !== 'MISSING') setPaint(Math.max(0, status.trayGram));
  }, [status]);

  useEffect(() => {
    const hinh = drawing.current;
    if (!hinh || !status) return;
    const { goal } = hinh;
    goal.pump = online ? PUMP_STATES.indexOf(status.state) : -1;
    goal.flowing = Date.now() - lastRise < 1500;
    goal.stirring = online && status.state === 'STIR';
    goal.trayAway = away;
    goal.gram = paint;
    if (sum(status.gram) > 0) goal.color = mixColor(status.gram);
    else if (sum(status.target) > 0) goal.color = mixColor(status.target);
    goal.level = status.level.map((percent) => Math.max(0, percent));
  }, [ready, status, online, lastRise, away, paint]);

  const scale = !status ? '–' : away ? 'chưa có khay' : status.tray === 'DIRTY' ? `khay có ${oneDigit(paint)} g màu` : 'khay trống';
  return (
    <div id="machine" className="card" ref={view}>
      {broken && <p className="note">Trình duyệt này không vẽ được hình 3D. Các phần khác vẫn dùng bình thường.</p>}
      <div id="readings">
        <div aria-live="polite">Cân: {scale}</div>
        <div>Mức màu: {NAMES.map((name, i) => `${name.toLowerCase()} ${levelText(status?.level[i])}`).join(' · ')}</div>
      </div>
      <div id="tools">
        <label><input type="checkbox" checked={xray} onChange={(event) => setXray(event.target.checked)} /> Nhìn xuyên vỏ</label>
        {/* iPhone không cho phóng to một phần trang */}
        {document.fullscreenEnabled && (
          <button type="button" onClick={() => (full ? document.exitFullscreen() : view.current!.requestFullscreen())}>
            {full ? 'Thu nhỏ' : 'Phóng to'}
          </button>
        )}
        {/* Chỉ có ở máy mô phỏng: thay tay người. Máy chỉ biết qua số cân */}
        {byHand && !away && <button type="button" onClick={() => onTray('lift')}>Nhấc khay</button>}
        {byHand && away && paint >= 0.5 && (
          <button type="button" onClick={() => { onTray('pour'); setPaint(0); }}>Đổ màu đi</button>
        )}
        {byHand && away && <button type="button" onClick={() => onTray('place')}>Đặt khay lại</button>}
      </div>
    </div>
  );
}

export const levelText = (percent: number | undefined) => (percent === undefined ? '–' : percent < 0 ? 'Lỗi' : `${percent}%`);
