// Trang đầu: các máy được dùng, mỗi máy một thẻ.
import { useState, type FormEvent } from 'react';
import { api, type Alert, type Device } from './api.ts';
import type { Live } from './App.tsx';
import { MaCaiDat } from './CaiDatMay.tsx';
import { MucMau } from './ChiTietMay.tsx';
import { alertText, errorText, shortDate, STATES } from './chu.ts';
import { css, mixColor, oneDigit, shownTotal, sum } from './mau.ts';
import { isMixing } from './may.ts';
import { useRecipes } from './ten-mau.ts';

type Props = { devices: Device[]; alerts: Alert[]; live: Record<string, Live>; connected: boolean; admin: boolean; reload(): Promise<unknown> };

export function DanhSachMay({ devices, alerts, live, connected, admin, reload }: Props) {
  const [adding, setAdding] = useState(false);
  const { fullName } = useRecipes();
  const active = devices.filter((device) => !device.revokedAt);
  const revoked = devices.filter((device) => device.revokedAt);
  return (
    <>
      <header>
        <h1>Các máy</h1>
        {!connected && <span className="online">Mất kết nối server, đang thử lại</span>}
        {admin && <button type="button" className="main" onClick={() => setAdding(true)}>Thêm máy</button>}
      </header>
      <main>
        {adding && <ThemMay onDone={() => setAdding(false)} reload={reload} />}
        {active.length === 0 && (
          <p>{admin ? 'Chưa có máy nào. Bấm "Thêm máy" để lấy mã cài đặt cho máy đầu tiên.' : 'Bạn chưa được giao máy nào. Hãy nhờ quản trị viên giao máy.'}</p>
        )}
        <div className="cards">
          {active.map((device) => <TheMay key={device.id} device={device} live={connected ? live[device.id] : undefined} fullName={fullName} alerts={alerts.filter((alert) => alert.device === device.id && alert.kind !== 'offline')} />)}
        </div>
        {admin && revoked.length > 0 && (
          <section className="card list">
            <h2>Đã thu hồi</h2>
            {revoked.map((device) => <p key={device.id}><a href={`#/may/${device.id}/cai-dat`}>{device.name}</a> ({device.id}), từ {shortDate(device.revokedAt!)}</p>)}
          </section>
        )}
      </main>
    </>
  );
}

type CardProps = { device: Device; live?: Live; fullName(label: string): string; alerts: Alert[] };
function TheMay({ device, live, fullName, alerts }: CardProps) {
  const online = live?.online ?? false;
  const status = live?.status ?? null;
  const mixing = online && isMixing(status);
  let text = 'Ngoại tuyến';
  if (!online && device.lastSeen) text = `Mất liên lạc từ ${new Date(device.lastSeen * 1000).toLocaleString('vi', { timeStyle: 'short', dateStyle: 'short' })}`;
  if (online) text = !status ? 'Chờ dữ liệu' : status.error ? errorText(status.error) : STATES[status.state];
  if (online && status?.state === 'IDLE' && status.tray === 'MISSING') text = 'Chờ đặt khay';
  const total = sum(status?.target ?? [0]);
  const pumped = status ? shownTotal(status) : 0;
  return (
    <a className="card device" href={`#/may/${device.id}`}>
      <div className="line">
        <h2>{device.name}</h2>
        <span className={online ? 'online on' : 'online'}>{online ? 'Trực tuyến' : 'Ngoại tuyến'}</span>
      </div>
      <p className={online && status?.error ? 'bad' : ''}>{text}</p>
      <div className="job">
        {mixing && status && (
          <>
            <i style={{ background: css(mixColor(status.target)) }} />
            <span>{fullName(status.label)}: {oneDigit(pumped)} / {Math.round(total)} g</span>
            <progress max={total} value={pumped} aria-label="Đã bơm" />
          </>
        )}
      </div>
      <MucMau level={online ? status?.level : undefined} />
      {alerts.map((alert) => <p key={alert.id} className="bad">{alertText(alert)}</p>)}
      <small>{device.id}</small>
    </a>
  );
}

function ThemMay({ onDone, reload }: { onDone(): void; reload(): Promise<unknown> }) {
  const [setup, setSetup] = useState('');
  const [error, setError] = useState('');
  async function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    try {
      const { setup } = await api<{ setup: string }>('POST', 'devices', Object.fromEntries(new FormData(event.currentTarget)));
      setSetup(setup);
      reload();
    } catch (problem) {
      setError((problem as Error).message);
    }
  }
  return (
    <section className="card list">
      <h2>Thêm máy</h2>
      {setup ? (
        <MaCaiDat setup={setup} onDone={onDone} />
      ) : (
        <form onSubmit={add} className="inline">
          <label>Tên máy <input name="name" maxLength={40} required autoFocus placeholder="Ví dụ: Máy phòng Lab" /></label>
          <button className="main">Thêm</button>
          <button type="button" onClick={onDone}>Hủy</button>
          <p role="alert" className="bad">{error}</p>
        </form>
      )}
    </section>
  );
}
