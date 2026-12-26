// Hiệu chuẩn cân, khay, chai và bơm. Web chỉ hướng dẫn và ra lệnh; máy tự đo rồi lưu hệ số vào flash của nó.
import { useState, type FormEvent } from 'react';
import { api, type Config, type Telemetry } from './api.ts';
import { errorAdvice, errorText } from './chu.ts';
import { NAMES, oneDigit } from './mau.ts';
import { isMixing } from './may.ts';
import { useLive } from './truc-tiep.ts';

const number = (value: number, digits: number) => value.toFixed(digits).replace('.', ',');

export function HieuChuan({ device, online }: { device: string; online: boolean }) {
  const [config, setConfig] = useState<Config | null>(null);
  const [status, setStatus] = useState<Telemetry | null>(null);
  const [message, setMessage] = useState('');
  const [busy, setBusy] = useState(false); // máy đang đo, khoảng 2 giây

  useLive(device, (event) => {
    if (event.type === 'config') setConfig(event.data);
    if (event.type === 'telemetry') setStatus(event.data);
    if (event.type === 'reply') {
      const { ok, error } = event.data;
      setBusy(false);
      setMessage(ok ? 'Máy đã làm xong bước này.' : `${errorText(error)}. ${errorAdvice(error)}`);
    }
  });

  async function run(step: string, color = 0, gram = 0) {
    setBusy(true);
    setMessage(step === 'pump' ? 'Đang gửi lệnh.' : 'Máy đang đo, đừng chạm vào cân.');
    try {
      await api('POST', `devices/${device}/calibrate`, { step, color, gram });
      setTimeout(() => setBusy(false), 8000); // không thấy trả lời thì cho bấm lại
    } catch (problem) {
      setMessage((problem as Error).message);
      setBusy(false);
    }
  }
  const byHand = (step: string) => api('POST', `devices/${device}/tray`, { step }).catch((problem) => setMessage(problem.message));
  const sendGram = (step: string, color = 0) => (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    run(step, color, Number(new FormData(event.currentTarget).get('gram')));
  };

  if (!online || !config) return <p>Máy phải đang trực tuyến thì mới hiệu chuẩn được.</p>;
  const off = busy || status === null;
  const pumping = status !== null && isMixing(status);
  return (
    <>
      {!config.ready && <p className="bad">Máy này chưa hiệu chuẩn xong nên chưa cho bơm. Làm lần lượt từ bước 1 đến bước 3.</p>}
      <p>Cân đang đọc: <b>{status ? `${oneDigit(status.trayGram + config.trayGram)} g` : '–'}</b></p>
      <p role="status">{pumping ? `Đang bơm thử: ${oneDigit(status!.weight)} g.` : message}</p>
      {config.simulated && (
        <fieldset>
          <legend>Máy mô phỏng: làm thay tay người</legend>
          <div className="actions">
            <button type="button" onClick={() => byHand('lift')}>Nhấc khay</button>
            <button type="button" onClick={() => byHand('weight')}>Đặt quả cân 500 g</button>
            <button type="button" onClick={() => byHand('unweight')}>Lấy quả cân ra</button>
            <button type="button" onClick={() => byHand('place')}>Đặt khay</button>
            <button type="button" onClick={() => byHand('pour')}>Đổ màu đi</button>
          </div>
        </fieldset>
      )}
      <ol className="calibrate">
        <li>
          <p>Lấy hết mọi thứ khỏi bàn cân.</p>
          <button type="button" disabled={off} onClick={() => run('zero')}>Lấy mốc 0</button>
          <small>Mốc hiện tại: {number(config.scaleZero, 0)}</small>
        </li>
        <li>
          <form onSubmit={sendGram('weight')}>
            <label>Đặt lên một vật đã biết khối lượng, rồi nhập số gam <input name="gram" type="number" min="10" max="5000" step="0.1" defaultValue="500" required /></label>
            <button disabled={off}>Chỉnh cân</button>
          </form>
          <small>Mỗi gam: {number(config.scalePerGram, 3)}</small>
        </li>
        <li>
          <p>Lấy vật đó ra, đặt khay rỗng cùng thanh khuấy lên.</p>
          <button type="button" disabled={off} onClick={() => run('tray')}>Cân khay</button>
          <small>Khay nặng {oneDigit(config.trayGram)} g</small>
        </li>
        <li>
          <p>Bơm thử 30 g từng màu vào khay để máy đo lượng chảy thêm sau khi tắt bơm. Khay đầy thì đổ đi rồi làm tiếp.</p>
          <div className="actions">
            {NAMES.map((name, i) => <button key={name} type="button" disabled={off || pumping} onClick={() => run('pump', i)}>{name}: tắt sớm {number(config.stopEarly[i], 2)} g</button>)}
          </div>
        </li>
        <li>
          <p>Chai đầy (mặt màu cách cảm biến 3 cm) chứa bao nhiêu gam? Máy dùng số này để biết còn đủ màu không.</p>
          {NAMES.map((name, i) => (
            <form key={name + config.gramPerPercent[i]} onSubmit={sendGram('bottle', i)}>
              <label>{name} <input name="gram" type="number" min="10" max="5000" defaultValue={Math.round(config.gramPerPercent[i] * 100)} required /></label>
              <button disabled={off}>Lưu</button>
            </form>
          ))}
        </li>
      </ol>
      <small>Firmware {config.firmware}{config.simulated && ', bản mô phỏng'}</small>
    </>
  );
}
