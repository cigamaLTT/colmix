// Quản lý người dùng và xem nhật ký quản trị, chỉ quản trị viên thấy.
import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { api, type AuditLine, type Device, type User } from './api.ts';
import { shortTime } from './chu.ts';

const ROLES = { operator: 'Người pha', admin: 'Quản trị viên' };

export function NguoiDung({ devices, me }: { devices: Device[]; me: User }) {
  const [users, setUsers] = useState<User[]>([]);
  const [lines, setLines] = useState<AuditLine[]>([]);
  const [message, setMessage] = useState('');
  const [adding, setAdding] = useState(false);

  const load = useCallback(async () => {
    setUsers(await api('GET', 'users'));
    setLines(await api('GET', 'audit'));
  }, []);
  useEffect(() => { load().catch((problem) => setMessage(problem.message)); }, [load]);

  async function run(work: () => Promise<unknown>, done: string) {
    try {
      await work();
      setMessage(done);
      await load();
      return true;
    } catch (problem) {
      setMessage((problem as Error).message);
      return false;
    }
  }
  async function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const body = Object.fromEntries(new FormData(event.currentTarget));
    if (await run(() => api('POST', 'users', body), `Đã thêm ${body.name}. Lần đầu đăng nhập, người này phải đổi mật khẩu.`)) setAdding(false);
  }

  return (
    <>
      <header>
        <h1>Người dùng</h1>
        <button type="button" className="main" onClick={() => setAdding(!adding)}>Thêm người dùng</button>
      </header>
      <main>
        <p role="status">{message}</p>
        {adding && (
          <form className="card inline list" onSubmit={add}>
            <label>Tên đăng nhập <input name="name" maxLength={32} required autoFocus autoCapitalize="none" autoComplete="off" /></label>
            <label>Mật khẩu ban đầu <input name="password" minLength={8} maxLength={72} required autoComplete="off" /></label>
            <label>Vai trò <ChonVaiTro name="role" /></label>
            <button className="main">Thêm</button>
          </form>
        )}
        <div className="cards wide-cards">
          {users.map((user) => (
            <TheNguoiDung
              key={JSON.stringify(user)} // server trả số liệu mới thì vẽ lại thẻ từ đầu
              user={user}
              isMe={user.id === me.id}
              devices={devices.filter((device) => !device.revokedAt || user.devices.includes(device.id))}
              onSave={(next) => run(() => api('PUT', `users/${user.id}`, next), `Đã lưu ${user.name}.`)}
              onPassword={(password) => run(() => api('POST', `users/${user.id}/password`, { password }), `Đã đặt lại mật khẩu cho ${user.name}.`)}
            />
          ))}
        </div>
        <section className="card list">
          <h2>Nhật ký quản trị</h2>
          {lines.length === 0 && <p>Chưa có thao tác nào.</p>}
          <ul className="audit">
            {lines.map((line, i) => <li key={i}><time>{shortTime(line.at)}</time> <b>{line.user}</b> {line.action} <span>{line.detail}</span></li>)}
          </ul>
        </section>
      </main>
    </>
  );
}

function ChonVaiTro(props: React.ComponentProps<'select'>) {
  return <select {...props}>{Object.entries(ROLES).map(([value, text]) => <option key={value} value={value}>{text}</option>)}</select>;
}

type CardProps = { user: User; isMe: boolean; devices: Device[]; onSave(user: User): Promise<boolean>; onPassword(password: string): Promise<boolean> };

function TheNguoiDung({ user, isMe, devices, onSave, onPassword }: CardProps) {
  const [draft, setDraft] = useState(user);
  const [password, setPassword] = useState('');
  const changed = JSON.stringify(draft) !== JSON.stringify(user);
  const toggle = (id: string) => {
    const has = draft.devices.includes(id);
    setDraft({ ...draft, devices: has ? draft.devices.filter((other) => other !== id) : [...draft.devices, id] });
  };
  return (
    <section className={user.disabled ? 'card person locked' : 'card person'}>
      <div className="line">
        <h2>{user.name}{isMe && ' (bạn)'}</h2>
        {user.disabled && <span className="bad">Đã khóa</span>}
      </div>
      <label>Vai trò
        <ChonVaiTro value={draft.role} onChange={(event) => setDraft({ ...draft, role: event.target.value as User['role'] })} />
      </label>
      {draft.role === 'operator' ? (
        <fieldset>
          <legend>Được dùng máy</legend>
          {devices.length === 0 && <p>Chưa có máy nào.</p>}
          {devices.map((device) => (
            <label key={device.id} className="check">
              <input type="checkbox" checked={draft.devices.includes(device.id)} onChange={() => toggle(device.id)} /> {device.name}
            </label>
          ))}
        </fieldset>
      ) : (
        <p>Dùng được mọi máy.</p>
      )}
      <label className="check">
        <input type="checkbox" checked={draft.disabled} onChange={(event) => setDraft({ ...draft, disabled: event.target.checked })} /> Khóa tài khoản
      </label>
      <button type="button" className="main" disabled={!changed} onClick={() => onSave(draft)}>Lưu thay đổi</button>
      {!isMe && (
        <form className="inline" onSubmit={async (event) => { event.preventDefault(); if (await onPassword(password)) setPassword(''); }}>
          <label>Đặt lại mật khẩu <input value={password} onChange={(event) => setPassword(event.target.value)} minLength={8} maxLength={72} required autoComplete="off" /></label>
          <button>Đặt lại</button>
        </form>
      )}
    </section>
  );
}
