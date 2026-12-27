// Cài đặt một máy, chỉ quản trị viên thấy: tên, mã cài đặt, thu hồi.
import { useRef, useState, type FormEvent } from 'react';
import { api, type Device } from './api.ts';
import { shortDate } from './chu.ts';
import { HieuChuan } from './HieuChuan.tsx';
import { ThoiGianKhuay } from './ThoiGianKhuay.tsx';
import { ThuDongCo } from './ThuDongCo.tsx';
import { HoiLai } from './HoiLai.tsx';

// Mã cài đặt có khóa của máy trong đó. Server chỉ giữ mã băm nên không xem lại được.
export function MaCaiDat({ setup, onDone }: { setup: string; onDone(): void }) {
  const [copied, setCopied] = useState(false);
  const text = useRef<HTMLTextAreaElement>(null);
  function copy() {
    // Trang mở bằng http:// trong mạng nội bộ thì không có navigator.clipboard, phải dùng cách cũ
    text.current!.select();
    if (navigator.clipboard) navigator.clipboard.writeText(setup).then(() => setCopied(true), () => {});
    else setCopied(document.execCommand('copy'));
  }
  const { host } = JSON.parse(setup) as { host: string };
  return (
    <div className="setup">
      <p><b>Mã cài đặt chỉ hiện một lần.</b> Ai có mã này thì giả làm máy đó được, nên đừng gửi cho người khác.</p>
      <textarea ref={text} readOnly value={setup} rows={4} aria-label="Mã cài đặt" onFocus={(event) => event.currentTarget.select()} />
      <div className="actions">
        <button type="button" className="main" onClick={copy}>
          {copied ? 'Đã chép' : 'Chép mã'}
        </button>
        <button type="button" onClick={onDone}>Xong</button>
      </div>
      <ol>
        <li>Cắm điện cho máy. Máy mới tự phát một Wi-Fi tên COLMIX-…, tên và mật khẩu ghi trên nhãn dán ở máy. Máy đã cài rồi thì giữ nút BOOT trên board ESP32 khoảng 4 giây rồi thả.</li>
        <li>Chép mã này sang điện thoại, vào Wi-Fi đó, mở http://192.168.4.1.</li>
        <li>Chọn Wi-Fi của nơi đặt máy, nhập mật khẩu, dán mã rồi lưu. Máy thử nối ngay, sai thì báo. Khoảng một phút sau máy hiện Trực tuyến ở trang này.</li>
      </ol>
      {(host === 'localhost' || host.startsWith('127.')) && (
        <p>Mã này ghi địa chỉ server là {host}, máy pha màu không tới được địa chỉ này. Đặt biến MQTT_HOST thành địa chỉ của server trong mạng rồi cấp mã mới.</p>
      )}
    </div>
  );
}

export function CaiDatMay({ device, online, reload }: { device: Device; online: boolean; reload(): Promise<unknown> }) {
  const [message, setMessage] = useState('');
  const [setup, setSetup] = useState('');
  const [asking, setAsking] = useState<'key' | 'revoke' | null>(null);

  async function run(work: () => Promise<unknown>, done: string) {
    setAsking(null);
    try {
      await work();
      setMessage(done);
      await reload();
    } catch (problem) {
      setMessage((problem as Error).message);
    }
  }
  const rename = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const body = Object.fromEntries(new FormData(event.currentTarget));
    run(() => api('PATCH', `devices/${device.id}`, body), 'Đã đổi tên.');
  };
  const newKey = () => run(async () => setSetup((await api<{ setup: string }>('POST', `devices/${device.id}/key`)).setup), '');
  const revoke = () => run(() => api('DELETE', `devices/${device.id}`), 'Đã thu hồi. Máy bị ngắt và không nối lại được.');

  return (
    <>
      <header>
        <div>
          <p className="over"><a href="#/">Các máy</a> / <a href={`#/may/${device.id}`}>{device.name}</a></p>
          <h1>Cài đặt máy</h1>
        </div>
        <span className={online ? 'online on' : 'online'}>{device.revokedAt ? 'Đã thu hồi' : online ? 'Trực tuyến' : 'Ngoại tuyến'}</span>
      </header>
      <main className="columns">
        <p role="status" className="wide">{message}</p>
        <section className="card">
          <h2>Tên máy</h2>
          <form onSubmit={rename}>
            <label>Tên hiện trên web <input name="name" defaultValue={device.name} maxLength={40} required /></label>
            <button>Lưu tên</button>
          </form>
          <p>Mã máy: {device.id}. Thêm ngày {shortDate(device.createdAt)}.</p>
        </section>
        <section className="card">
          <h2>Kết nối</h2>
          {setup ? (
            <MaCaiDat setup={setup} onDone={() => setSetup('')} />
          ) : (
            <>
              <p>Lấy mã cài đặt mới khi thay board, mất mã cũ, hoặc nghi khóa bị lộ. Khóa cũ hết dùng được ngay.</p>
              <div className="actions">
                <button type="button" onClick={() => setAsking('key')}>Cấp mã cài đặt mới</button>
                {!device.revokedAt && <button type="button" className="danger" onClick={() => setAsking('revoke')}>Thu hồi máy</button>}
              </div>
            </>
          )}
        </section>
        {!device.revokedAt && (
          <section className="card wide">
            <h2>Thời gian khuấy</h2>
            <ThoiGianKhuay device={device.id} online={online} />
          </section>
        )}
        {!device.revokedAt && (
          <section className="card wide">
            <h2>Thử động cơ</h2>
            <ThuDongCo device={device.id} online={online} />
          </section>
        )}
        {!device.revokedAt && (
          <section className="card wide">
            <h2>Hiệu chuẩn</h2>
            <HieuChuan device={device.id} online={online} />
          </section>
        )}
      </main>
      {asking === 'key' && (
        <HoiLai question={`Cấp mã mới cho ${device.name}? Máy sẽ mất kết nối đến khi được cài lại bằng mã mới.`} action="Cấp mã mới" onYes={newKey} onNo={() => setAsking(null)} />
      )}
      {asking === 'revoke' && (
        <HoiLai question={`Thu hồi ${device.name}? Máy bị ngắt ngay. Lịch sử vẫn giữ. Muốn dùng lại thì cấp mã cài đặt mới.`} action="Thu hồi" onYes={revoke} onNo={() => setAsking(null)} />
      )}
    </>
  );
}
