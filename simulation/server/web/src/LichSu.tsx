// Trang lịch sử của mọi máy: lọc và xuất CSV.
import { useEffect, useState } from 'react';
import { api, type Batch, type Device, type User } from './api.ts';
import { errorText, madeBy, shortTime, STATES } from './chu.ts';
import { css, mixColor, NAMES, oneDigit, shownGram, sum } from './mau.ts';
import { useRecipes } from './ten-mau.ts';

// Một mẻ: chấm màu, tên, kết quả, số gam. Dùng ở đây và ở trang của từng máy.
export function DongLichSu({ batch, name, device }: { batch: Batch; name: string; device?: string }) {
  const good = batch.state === 'DONE';
  // Chỉ ghi những màu mẻ này có dùng. Mất điện thì không biết đã bơm bao nhiêu.
  const amounts = NAMES.map((paint, i) => `${paint} ${batch.state === 'POWER_LOSS' ? '?' : oneDigit(shownGram(batch)[i])}/${oneDigit(batch.target[i])}`);
  const weighed = `Cân được ${batch.gram.map((gram) => gram.toFixed(2).replace('.', ',')).join(' / ')} g`;
  return (
    <>
      <i style={{ background: css(mixColor(batch.target)) }} />
      <b>{name}, {Math.round(sum(batch.target))} g</b>
      <span className={good ? 'result' : 'result bad'}>{good ? '✓ ' : '✕ '}{batch.error ? errorText(batch.error) : STATES[batch.state]}</span>
      <span className="amounts" title={batch.state === 'DONE' ? weighed : undefined}>{amounts.filter((_, i) => batch.target[i] > 0).join(', ')} g</span>
      <time>{shortTime(batch.finishedAt)}</time>
      <span className="who">{device && `${device} · `}{madeBy(batch)}</span>
    </>
  );
}

const EMPTY = { device: '', user: '', state: '', from: '', to: '' };

export function LichSu({ devices, user, start }: { devices: Device[]; user: User; start: URLSearchParams }) {
  const [showFilter, setShowFilter] = useState(false); // chỉ cho điện thoại, màn hình rộng thì bộ lọc luôn hiện
  const [filter, setFilter] = useState({ ...EMPTY, device: start.get('device') ?? '' });
  const [list, setList] = useState<Batch[] | null>(null);
  const [more, setMore] = useState(false); // còn mẻ cũ hơn chưa tải
  const [people, setPeople] = useState<User[]>([]);
  const [error, setError] = useState('');
  const { fullName } = useRecipes();
  const query = new URLSearchParams(Object.entries(filter).filter(([, value]) => value !== '')).toString();

  useEffect(() => {
    let old = false; // lọc tiếp trước khi có trả lời thì bỏ trả lời cũ
    api<Batch[]>('GET', 'batches?' + query)
      .then((batches) => {
        if (old) return;
        setList(batches);
        setMore(batches.length === 50);
        setError('');
      })
      .catch((problem) => !old && setError(problem.message));
    return () => { old = true; };
  }, [query]);
  useEffect(() => {
    if (user.role === 'admin') api<User[]>('GET', 'users').then(setPeople).catch(() => {});
  }, [user.role]);

  async function loadMore() {
    const last = list!.at(-1)!;
    const before = encodeURIComponent(last.finishedAt + last.device + last.commandId);
    try {
      const older = await api<Batch[]>('GET', `batches?${query}&before=${before}`);
      setList([...list!, ...older]);
      setMore(older.length === 50);
    } catch (problem) {
      setError((problem as Error).message);
    }
  }

  const field = (key: keyof typeof EMPTY) => ({
    value: filter[key],
    onChange: (event: { target: { value: string } }) => setFilter({ ...filter, [key]: event.target.value }),
  });
  const names = Object.fromEntries(devices.map((device) => [device.id, device.name]));

  return (
    <>
      <header>
        <h1>Lịch sử pha</h1>
        <a className="button" href={`/api/batches.csv?${query}`} download>Xuất CSV</a>
      </header>
      <main>
        <button type="button" className="phone" aria-expanded={showFilter} onClick={() => setShowFilter(!showFilter)}>
          {showFilter ? 'Ẩn bộ lọc' : `Bộ lọc${query ? ' (đang lọc)' : ''}`}
        </button>
        <form className={showFilter ? 'card filters' : 'card filters closed'} onSubmit={(event) => event.preventDefault()}>
          <label>Máy
            <select {...field('device')}>
              <option value="">Tất cả</option>
              {devices.map((device) => <option key={device.id} value={device.id}>{device.name}</option>)}
            </select>
          </label>
          <label>Người pha
            <select {...field('user')}>
              <option value="">Tất cả</option>
              {(user.role === 'admin' ? people : [user]).map(({ name }) => <option key={name}>{name}</option>)}
            </select>
          </label>
          <label>Kết quả
            <select {...field('state')}>
              <option value="">Tất cả</option>
              {['DONE', 'STOPPED', 'ERROR', 'POWER_LOSS'].map((state) => <option key={state} value={state}>{STATES[state]}</option>)}
            </select>
          </label>
          <label>Từ ngày <input type="date" {...field('from')} /></label>
          <label>Đến ngày <input type="date" {...field('to')} /></label>
          <button type="button" disabled={query === ''} onClick={() => setFilter(EMPTY)}>Bỏ lọc</button>
        </form>
        <section className="card list">
          {error && <p role="alert" className="bad">{error}</p>}
          {list === null && !error && <p>Đang tải.</p>}
          {list?.length === 0 && <p>{query ? 'Không có mẻ nào hợp với điều kiện lọc.' : 'Chưa có mẻ nào. Mẻ pha xong sẽ hiện ở đây.'}</p>}
          {list?.map((batch) => (
            <div key={batch.device + batch.commandId} className="batch">
              <DongLichSu batch={batch} name={fullName(batch.label)} device={names[batch.device] ?? batch.device} />
            </div>
          ))}
          {more && <button type="button" onClick={loadMore}>Xem thêm</button>}
        </section>
      </main>
    </>
  );
}
