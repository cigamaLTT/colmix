/*
  Giao diện COLMIX. Các file:
    App.tsx          khung trang, chọn trang theo địa chỉ
    DangNhap.tsx     đăng nhập, đổi mật khẩu được cấp
    DanhSachMay.tsx  các máy được dùng, đang làm gì
    ChiTietMay.tsx   một máy: chọn màu, pha, theo dõi
      DiaMau.tsx, MayHinh.tsx (may-hinh.js), BieuDo.tsx   các phần của trang đó
    CaiDatMay.tsx    tên, khóa, thu hồi máy
      HieuChuan.tsx  hướng dẫn hiệu chuẩn từng bước
    CanhBao.tsx      chuyện cần để ý ở các máy
    LichSu.tsx       lịch sử có lọc, xuất CSV
    NguoiDung.tsx    người dùng và nhật ký quản trị
    TaiKhoan.tsx     mật khẩu của mình, giao diện sáng tối
    api.ts, truc-tiep.ts, may.ts   lấy dữ liệu từ server
    mau.ts (pha-mau.js), ten-mau.ts   tính màu, tên màu
    chu.ts           đổi mã của máy thành chữ
*/
import { useCallback, useEffect, useState, type ReactNode } from 'react';
import { api, SIGNED_OUT, type Alert, type Device, type Telemetry, type User } from './api.ts';
import { CanhBao } from './CanhBao.tsx';
import { CaiDatMay } from './CaiDatMay.tsx';
import { ChiTietMay } from './ChiTietMay.tsx';
import { DangNhap } from './DangNhap.tsx';
import { DanhSachMay } from './DanhSachMay.tsx';
import { LichSu } from './LichSu.tsx';
import { NguoiDung } from './NguoiDung.tsx';
import { TaiKhoan } from './TaiKhoan.tsx';
import { useLive } from './truc-tiep.ts';

// Địa chỉ trang nằm sau dấu #, ví dụ #/may/may-01/cai-dat, nên server không cần biết có những trang nào
function useRoute() {
  const [hash, setHash] = useState(location.hash);
  useEffect(() => {
    const listener = () => {
      setHash(location.hash);
      scrollTo(0, 0);
    };
    addEventListener('hashchange', listener);
    return () => removeEventListener('hashchange', listener);
  }, []);
  const [path, query] = hash.replace(/^#\/?/, '').split('?');
  return { parts: path.split('/'), query: new URLSearchParams(query) };
}

export function App() {
  const [user, setUser] = useState<User | null | undefined>(undefined); // undefined: chưa biết đã đăng nhập chưa
  useEffect(() => {
    const signOut = () => setUser(null);
    addEventListener(SIGNED_OUT, signOut);
    api<User>('GET', 'me').then(setUser).catch(() => setUser(null));
    return () => removeEventListener(SIGNED_OUT, signOut);
  }, []);

  if (user === undefined) return null;
  if (user === null || user.mustChange) return <DangNhap user={user} onDone={setUser} />;
  return <Site key={user.id} user={user} onUser={setUser} />;
}

export type Live = { online: boolean; status: Telemetry | null };

function Site({ user, onUser }: { user: User; onUser(user: User | null): void }) {
  const { parts, query } = useRoute();
  const [devices, setDevices] = useState<Device[] | null>(null);
  const [live, setLive] = useState<Record<string, Live>>({}); // trạng thái mới nhất của mọi máy
  const [alerts, setAlerts] = useState<Alert[]>([]);
  const admin = user.role === 'admin';

  const loadAlerts = useCallback(() => api<Alert[]>('GET', 'alerts').then(setAlerts).catch(() => {}), []);
  const reload = useCallback(() => {
    loadAlerts();
    return api<Device[]>('GET', 'devices').then(setDevices).catch(() => {});
  }, [loadAlerts]);
  const connected = useLive('', ({ device, type, data }) => {
    if (type === 'alert') reload(); // tải cả danh sách máy, để có giờ mất liên lạc
    if (type === 'status') setLive((all) => ({ ...all, [device]: { status: all[device]?.status ?? null, online: data === 'online' } }));
    if (type === 'telemetry') setLive((all) => ({ ...all, [device]: { online: all[device]?.online ?? true, status: data } }));
  }, reload); // nối lại được, hay quyền vừa đổi, thì tải lại danh sách máy

  const open = alerts.filter((alert) => !alert.endedAt);
  let page: ReactNode = null;
  const [name, id, sub] = parts;
  if (devices === null) page = <main><p>Đang tải.</p></main>;
  else if (name === 'may') {
    const device = devices.find((d) => d.id === id);
    if (!device) page = <main><p>Không có máy này, hoặc bạn chưa được giao máy này. <a href="#/">Về danh sách máy</a></p></main>;
    else if (sub === 'cai-dat' && admin) page = <CaiDatMay key={id} device={device} online={connected && !!live[id]?.online} reload={reload} />;
    else page = <ChiTietMay key={id} device={device} user={user} />;
  } else if (name === 'lich-su') page = <LichSu key={query.toString()} devices={devices} user={user} start={query} />;
  else if (name === 'canh-bao') page = <CanhBao alerts={alerts} devices={devices} reload={loadAlerts} />;
  else if (name === 'nguoi-dung' && admin) page = <NguoiDung devices={devices} me={user} />;
  else if (name === 'tai-khoan') page = <TaiKhoan user={user} onUser={onUser} />;
  else page = <DanhSachMay devices={devices} alerts={open} live={live} connected={connected} admin={admin} reload={reload} />;

  const links: { to: string; text: string; icon: ReactNode; on: boolean; count?: number }[] = [
    { to: '', text: 'Các máy', icon: <><rect x="4" y="4" width="7" height="16" rx="2" /><rect x="14" y="4" width="6" height="7" rx="2" /><rect x="14" y="14" width="6" height="6" rx="2" /></>, on: name === '' || name === 'may' },
    { to: 'canh-bao', text: 'Cảnh báo', icon: <><path d="M6 16v-5a6 6 0 0 1 12 0v5l2 2H4z" /><path d="M10 21h4" /></>, on: name === 'canh-bao', count: open.length },
    { to: 'lich-su', text: 'Lịch sử', icon: <><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" /></>, on: name === 'lich-su' },
    ...(admin ? [{ to: 'nguoi-dung', text: 'Người dùng', icon: <><circle cx="9" cy="8" r="4" /><path d="M2 21a7 7 0 0 1 14 0M16 4a4 4 0 0 1 0 8M19 21a7 7 0 0 0-3-6" /></>, on: name === 'nguoi-dung' }] : []),
    { to: 'tai-khoan', text: 'Tài khoản', icon: <><circle cx="12" cy="8" r="4" /><path d="M4 21a8 8 0 0 1 16 0" /></>, on: name === 'tai-khoan' },
  ];

  return (
    <>
      <aside id="sidebar">
        <a id="brand" href="#/">
          <img src="/logo.svg" alt="" width="42" height="42" />
          <span>COLMIX<small>Máy pha màu IoT</small></span>
        </a>
        <nav aria-label="Các trang">
          {links.map(({ to, text, icon, on, count }) => (
            <a key={to} href={'#/' + to} aria-current={on ? 'page' : undefined}>
              <svg viewBox="0 0 24 24" aria-hidden="true">{icon}</svg>
              {text}
              {!!count && <b className="count" aria-label={`${count} cảnh báo`}>{count}</b>}
            </a>
          ))}
        </nav>
      </aside>
      {page}
    </>
  );
}
