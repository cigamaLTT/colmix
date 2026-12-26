// Máy khuấy bao lâu sau khi bơm xong. Lưu trong flash của từng máy.
import { useState, type FormEvent } from 'react';
import { api, type Config } from './api.ts';
import { errorText } from './chu.ts';
import { useLive } from './truc-tiep.ts';

export function ThoiGianKhuay({ device, online }: { device: string; online: boolean }) {
  const [config, setConfig] = useState<Config | null>(null);
  const [message, setMessage] = useState('');
  useLive(device, (event) => {
    if (event.type === 'config') setConfig(event.data);
    if (event.type === 'reply' && !event.data.ok) setMessage(errorText(event.data.error));
  });

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const seconds = Number(new FormData(event.currentTarget).get('seconds'));
    try {
      await api('POST', `devices/${device}/calibrate`, { step: 'stir', seconds });
      setMessage(seconds === 0 ? 'Đã lưu. Máy sẽ không khuấy.' : `Đã lưu. Từ lần khuấy tới, máy khuấy ${seconds} giây.`);
    } catch (problem) {
      setMessage((problem as Error).message);
    }
  }

  if (!online || !config) return <p>Máy phải đang trực tuyến thì mới chỉnh được.</p>;
  if (config.stirSeconds === undefined) return <p>Firmware của máy chưa hỗ trợ, hãy nạp bản mới.</p>;
  return (
    <form key={config.stirSeconds} onSubmit={save}>
      <label>Khuấy sau khi bơm xong, tính bằng giây <input name="seconds" type="number" min="0" max="1800" defaultValue={config.stirSeconds} required /></label>
      <button>Lưu</button>
      <p role="status">{message || 'Để 0 là không khuấy.'}</p>
    </form>
  );
}
