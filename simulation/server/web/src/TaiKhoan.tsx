// Tài khoản của mình: đổi mật khẩu, đăng xuất, giao diện sáng hay tối.
import { useState, type FormEvent } from 'react';
import { api, type User } from './api.ts';

const THEMES = { '': 'Theo máy', light: 'Sáng', dark: 'Tối' };

export function applyTheme() {
  document.documentElement.style.colorScheme = localStorage.getItem('giao-dien') || 'light dark';
}

export function DoiMatKhau({ user, onDone }: { user: User; onDone(user: User): void }) {
  const [error, setError] = useState('');
  async function change(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const { old, first, second } = Object.fromEntries(new FormData(form));
    if (first !== second) return setError('Hai lần nhập mật khẩu mới không giống nhau.');
    try {
      const changed = await api<User>('POST', 'password', { old, new: first });
      form.reset();
      setError('');
      onDone(changed);
    } catch (problem) {
      setError((problem as Error).message);
    }
  }
  return (
    <form onSubmit={change}>
      <input type="hidden" name="username" autoComplete="username" value={user.name} />
      <label>Mật khẩu cũ <input name="old" type="password" autoComplete="current-password" required /></label>
      <label>Mật khẩu mới, từ 8 ký tự <input name="first" type="password" autoComplete="new-password" minLength={8} maxLength={72} required /></label>
      <label>Nhập lại mật khẩu mới <input name="second" type="password" autoComplete="new-password" required /></label>
      <p role="alert" className="bad">{error}</p>
      <button className="main">Đổi mật khẩu</button>
    </form>
  );
}

export function TaiKhoan({ user, onUser }: { user: User; onUser(user: User | null): void }) {
  const [theme, setTheme] = useState(localStorage.getItem('giao-dien') ?? '');
  const [done, setDone] = useState(false);
  function choose(value: string) {
    localStorage.setItem('giao-dien', value);
    setTheme(value);
    applyTheme();
  }
  return (
    <>
      <header>
        <h1>Tài khoản</h1>
        <button type="button" onClick={() => api('POST', 'logout').finally(() => onUser(null))}>Đăng xuất</button>
      </header>
      <main className="columns">
        <section className="card">
          <h2>{user.name}</h2>
          <p>{user.role === 'admin' ? 'Quản trị viên: dùng mọi máy, quản lý máy và người dùng.' : 'Người pha: dùng các máy được giao.'}</p>
          <fieldset>
            <legend>Giao diện</legend>
            {Object.entries(THEMES).map(([value, text]) => (
              <label key={value} className="check">
                <input type="radio" name="theme" checked={theme === value} onChange={() => choose(value)} /> {text}
              </label>
            ))}
          </fieldset>
        </section>
        <section className="card">
          <h2>Đổi mật khẩu</h2>
          <p>Đổi xong thì các thiết bị khác đang đăng nhập tài khoản này sẽ bị đăng xuất.</p>
          <DoiMatKhau user={user} onDone={(changed) => { onUser(changed); setDone(true); }} />
          {done && <p role="status">Đã đổi mật khẩu.</p>}
        </section>
      </main>
    </>
  );
}
