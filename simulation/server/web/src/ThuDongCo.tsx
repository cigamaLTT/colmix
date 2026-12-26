// Quay thử từng động cơ lúc lắp máy hoặc tìm chỗ hỏng. Không cần hiệu chuẩn, khay hay màu.
import { useState } from 'react';
import { api } from './api.ts';
import { errorAdvice, errorText } from './chu.ts';
import { NAMES } from './mau.ts';
import { isMixing } from './may.ts';
import { useLive, type Telemetry } from './truc-tiep.ts';

const MOTORS = [...NAMES.map((name) => `Bơm ${name.toLowerCase()}`), 'Khuấy'];

export function ThuDongCo({ device, online }: { device: string; online: boolean }) {
  const [status, setStatus] = useState<Telemetry | null>(null);
  const [seconds, setSeconds] = useState(3);
  const [last, setLast] = useState(0); // động cơ vừa bấm, 1 đến 4
  const [message, setMessage] = useState('');

  useLive(device, (event) => {
    if (event.type === 'telemetry') setStatus(event.data);
    if (event.type === 'reply' && !event.data.ok) setMessage(`${errorText(event.data.error)}. ${errorAdvice(event.data.error)}`);
  });

  const testing = status?.state === 'TEST';
  async function send(path: string, body?: object) {
    setMessage('');
    try {
      await api('POST', `devices/${device}/${path}`, body);
    } catch (problem) {
      setMessage((problem as Error).message);
    }
  }
  function test(motor: number) {
    setLast(motor);
    send('motor', { motor, seconds });
  }

  if (!online) return <p>Máy phải đang trực tuyến thì mới thử được.</p>;
  let line = message || 'Bấm một động cơ để quay thử. Hứng sẵn đầu xả của bơm.';
  if (testing) line = `${MOTORS[last - 1] ?? 'Động cơ'} đang được cấp điện. Nhìn xem có quay không.`;
  else if (status?.state === 'ERROR' && status.error === 'Driver qua tai') line = `${errorText(status.error)}. ${errorAdvice(status.error)}`;
  return (
    <>
      <p role="status">{line}</p>
      <div className="actions">
        {MOTORS.map((name, i) => (
          <button key={name} type="button" disabled={testing || isMixing(status)} onClick={() => test(i + 1)}>{name}</button>
        ))}
        <button type="button" className="danger" onClick={() => send('stop')}>Dừng</button>
      </div>
      <label>Quay trong <select value={seconds} onChange={(event) => setSeconds(Number(event.target.value))}>
        {[1, 3, 5, 10].map((value) => <option key={value} value={value}>{value} giây</option>)}
      </select></label>
    </>
  );
}
