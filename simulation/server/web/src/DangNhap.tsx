// Màn hình đăng nhập. Mật khẩu do người khác cấp thì bắt đổi ngay tại đây.
import { useState, type FormEvent } from 'react';
import { api, type User } from './api.ts';
import { DoiMatKhau } from './TaiKhoan.tsx';

export function DangNhap({ user, onDone }: { user: User | null; onDone(user: User): void }) {
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function login(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    try {
      onDone(await api('POST', 'login', Object.fromEntries(new FormData(event.currentTarget))));
    } catch (problem) {
      setError((problem as Error).message);
      setBusy(false);
    }
  }

  return (
    <main className="login">
      <div className="card">
        <h1><img src="/logo.svg" alt="" width="44" height="44" /> COLMIX</h1>
        {user ? (
          <>
            <p>Mật khẩu này do người khác cấp. Hãy đặt mật khẩu của riêng bạn để bắt đầu dùng.</p>
            <DoiMatKhau user={user} onDone={onDone} />
          </>
        ) : (
          <form onSubmit={login}>
            <label>Tên đăng nhập <input name="name" autoComplete="username" autoCapitalize="none" required autoFocus /></label>
            <label>Mật khẩu <input name="password" type="password" autoComplete="current-password" required /></label>
            <p role="alert" className="bad">{error}</p>
            <button className="main" disabled={busy}>Đăng nhập</button>
          </form>
        )}
      </div>
    </main>
  );
}
