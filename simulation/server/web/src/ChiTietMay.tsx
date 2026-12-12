// Trang một máy: chọn màu, bấm pha, xem máy đang làm gì.
import { useCallback, useEffect, useEffectEvent, useRef, useState, type FormEvent } from 'react';
import { api, type Batch, type Device, type Recipe, type Telemetry, type User } from './api.ts';
import { BieuDo } from './BieuDo.tsx';
import { errorAdvice, errorText, PUMP_STATES, STATES } from './chu.ts';
import { DiaMau } from './DiaMau.tsx';
import { HoiLai } from './HoiLai.tsx';
import { DongLichSu } from './LichSu.tsx';
import {
  css, fromRatio, mixColor, NAMES, oneDigit, PAINTS, paintStyle, percentOf, recipeOf, removeAccents, rgbOf,
  sameColor, sameName, sum, type Color, type Three,
} from './mau.ts';
import { isMixing, next, noMachine, type LogLine, type Machine } from './may.ts';
import { levelText, MayHinh } from './MayHinh.tsx';
import { CUSTOM, useRecipes } from './ten-mau.ts';
import { useLive } from './truc-tiep.ts';

// Máy luôn chừa lại chừng này trong chai, giống RESERVE_GRAM trong sketch.ino
const RESERVE_GRAM = 50;

// Nhớ giờ bắt đầu, để tải lại trang giữa mẻ thì đồng hồ vẫn đúng
function startOf(job: string) {
  const saved = JSON.parse(localStorage.getItem('jobStart') ?? 'null');
  if (saved?.id === job) return saved.time as number;
  const time = Date.now();
  localStorage.setItem('jobStart', JSON.stringify({ id: job, time }));
  return time;
}

// Lý do chưa pha được, hoặc chuỗi rỗng nếu pha được. ESP32 vẫn tự kiểm tra lại.
function findProblem(connected: boolean, online: boolean, { status, config }: Machine, gram: number, recipe: Three) {
  if (!connected) return 'Mất kết nối tới server, đang thử lại.';
  if (!online && isMixing(status)) return 'Máy có thể vẫn đang pha, bấm DỪNG trên máy.';
  if (!online) return 'Máy ngoại tuyến. Bật ESP32 rồi đợi kết nối.';
  if (isMixing(status)) return '';
  if (config && !config.ready) return 'Máy chưa hiệu chuẩn. Quản trị viên vào Cài đặt để làm.';
  if (status?.tray === 'MISSING') return 'Cân thấy chưa có khay.';
  if (status?.tray === 'DIRTY') return `Cân thấy khay còn ${oneDigit(status.trayGram)} g màu, hãy đổ đi.`;
  if (!(gram >= 30 && gram <= 300)) return 'Nhập số gam từ 30 đến 300.';
  for (let i = 0; i < 3; i++) {
    const need = (gram * recipe[i]) / 100;
    if (need === 0 || !status || !config) continue;
    if (status.level[i] < 0) return `Cảm biến mức ngăn ${NAMES[i].toLowerCase()} hỏng hoặc đứt dây.`;
    const available = Math.max(0, status.level[i] * config.gramPerPercent[i] - RESERVE_GRAM);
    if (need > available) return `Không đủ ${NAMES[i].toLowerCase()}: cần ${Math.round(need)} g, bơm được ${Math.floor(available)} g.`;
  }
  return '';
}

export function ChiTietMay({ device, user }: { device: Device; user: User }) {
  const [machine, setMachine] = useState(noMachine);
  const { recipes, reload: loadRecipes, fullName: nameOf } = useRecipes();
  const [batches, setBatches] = useState<Batch[]>([]);
  const [color, setColor] = useState<Color>({ ...fromRatio([0, 30, 70]), name: 'Cam' });
  const [past, setPast] = useState<Color[]>([]); // các màu đã chọn trước đó, để hoàn tác
  const [gram, setGram] = useState(100);
  const [showJob, setShowJob] = useState(false); // đang hiện tiến độ mẻ pha thay cho phần chọn màu
  const [sending, setSending] = useState(false); // đã bấm Pha, chờ máy bắt đầu
  const [message, setMessage] = useState('');
  const lastJob = useRef('');

  // Tên có dấu của màu, hoặc null nếu là màu tự chọn
  const fullName = useCallback((label: string) => (nameOf(label) === CUSTOM ? null : nameOf(label)), [nameOf]);

  const loadBatches = useCallback(async () => setBatches(await api('GET', 'batches?device=' + device.id)), [device.id]);
  const showError = (error: Error) => setMessage(error.message);
  useEffect(() => {
    loadBatches().catch(showError);
  }, [loadBatches]);

  // Mở trang giữa mẻ thì tên màu tới trước danh sách màu; có danh sách rồi thì sửa lại cho có dấu
  useEffect(() => {
    setColor((old) => (old.name === null ? old : { ...old, name: fullName(old.name) }));
  }, [fullName]);

  const connected = useLive(
    device.id,
    (event) => {
      if (event.type === 'result') loadBatches().catch(showError);
      if (event.type === 'reply') {
        const { ok, error } = event.data;
        if (!ok) {
          setSending(false);
          setMessage(`Máy từ chối: ${errorText(error).toLowerCase()}. ${errorAdvice(error)}`);
        }
      }
      setMachine((old) => next(old, event, Date.now(), startOf));
      if (event.type === 'telemetry') followJob(event.data);
    },
    () => setMachine((old) => ({ ...old, logs: noMachine.logs })), // vừa nối lại: server gửi lại nhật ký từ đầu
  );
  const online = connected && machine.online;
  const { status } = machine;
  const mixing = isMixing(status);

  // Thấy mẻ mới bắt đầu thì chuyển sang hiện tiến độ, và chọn sẵn màu, cỡ của mẻ đó để "Pha lại"
  // luôn đúng, kể cả khi mẻ được bấm từ nút trên máy.
  function followJob(status: Telemetry) {
    if (status.state === 'IDLE') setShowJob(false); // khay đã được lấy ra, hoặc máy vừa khởi động lại
    if (!isMixing(status)) return;
    setShowJob(true);
    setSending(false);
    if (status.commandId === lastJob.current) return;
    lastJob.current = status.commandId;
    setMessage('');
    setGram(Math.round(sum(status.target)));
    pick({ ...fromRatio(percentOf(status.target)), name: fullName(status.label) });
  }

  // ---------- Chọn màu ----------
  function pick(next: Color, step = true) {
    if (step && !sameColor(color, next)) setPast((list) => [...list, color]);
    setColor(next);
    setMessage('');
  }
  function undo() {
    if (past.length === 0) return;
    setColor(past[past.length - 1]);
    setPast(past.slice(0, -1));
    setMessage('');
  }
  const onUndoKey = useEffectEvent((event: KeyboardEvent) => {
    if (!(event.ctrlKey || event.metaKey) || event.key !== 'z') return;
    if ((event.target as HTMLElement).tagName === 'INPUT' || showJob) return; // trong ô nhập thì để trình duyệt tự hoàn tác chữ
    event.preventDefault();
    undo();
  });
  useEffect(() => {
    const listener = (event: KeyboardEvent) => onUndoKey(event);
    document.addEventListener('keydown', listener);
    return () => document.removeEventListener('keydown', listener);
  }, []);

  // ---------- Pha và dừng ----------
  const recipe = recipeOf(color);
  const problem = findProblem(connected, online, machine, gram, recipe);
  useEffect(() => {
    if (!sending) return;
    const timer = setTimeout(() => {
      setSending(false);
      setMessage('Máy chưa trả lời, hãy bấm lại.');
    }, 8000);
    return () => clearTimeout(timer);
  }, [sending]);

  async function go() {
    setMessage('');
    try {
      if (mixing) {
        await api('POST', `devices/${device.id}/stop`);
        setMessage('Đã gửi lệnh dừng.');
        return;
      }
      setSending(true);
      const [c, m, y] = recipe;
      await api('POST', `devices/${device.id}/mix`, { label: removeAccents(color.name ?? CUSTOM), c, m, y, totalGram: gram });
    } catch (error) {
      setSending(false);
      showError(error as Error);
    }
  }

  function onGo() {
    go();
    scrollTo({ top: 0, behavior: 'instant' }); // màn hình nhỏ: phần tiến độ nằm phía trên nút
  }

  // Ba nút trên thân máy: xanh dương đổi màu, xanh lá bắt đầu, đỏ dừng
  function pressButton(name: 'next' | 'start' | 'stop') {
    if (name === 'stop' && mixing) go();
    if (name === 'start' && !mixing && !problem && !sending) go();
    if (name === 'next' && !mixing && !sending && recipes.length) {
      const { name, c, m, y } = recipes[(recipes.findIndex((r) => r.name === color.name) + 1) % recipes.length];
      setShowJob(false);
      pick({ ...fromRatio([c, m, y]), name });
    }
  }

  function reuse(batch: Batch) {
    setShowJob(false);
    setGram(Math.round(sum(batch.target)));
    pick({ ...fromRatio(percentOf(batch.target)), name: fullName(batch.label) });
    scrollTo({ top: 0, behavior: 'smooth' });
  }

  let title = status ? (status.error ? errorText(status.error) : STATES[status.state]) : 'Chờ dữ liệu';
  if (!connected) title = 'Mất kết nối server';
  else if (!online) title = mixing ? 'Mất liên lạc với máy' : 'Máy ngoại tuyến';
  else if (status?.tray === 'MISSING' && !mixing && !status.error) title = 'Chờ đặt khay';

  return (
    <>
      <header>
        <div>
          <p className="over"><a href="#/">Các máy</a> / {device.name}</p>
          <h1 id="state" aria-live="polite">{title}</h1>
        </div>
        <div className="head-tools">
          {user.role === 'admin' && <a className="button" href={`#/may/${device.id}/cai-dat`}>Cài đặt</a>}
          <span className={online ? 'online on' : 'online'}>{online ? 'Trực tuyến' : 'Ngoại tuyến'}</span>
        </div>
      </header>
      <main className="machine-page">
        <div id="panel" className="card">
          <div id="swap">
            <div id="choose" className={showJob ? 'off' : ''}>
              <DiaMau
                color={color}
                canUndo={past.length > 0}
                onPick={pick}
                onDragEnd={(before) => !sameColor(before, color) && setPast((list) => [...list, before])}
                onUndo={undo}
              />
              <MauDaLuu recipes={recipes} color={color} onPick={pick} reload={loadRecipes} />
              <ChonCo gram={gram} onChange={(value) => { setGram(value); setMessage(''); }} />
            </div>
            {showJob && status && (
              <TienDo
                status={status}
                name={fullName(status.label)}
                seconds={online ? Math.round((Date.now() - machine.startTime) / 1000) : null}
                onOther={mixing && online ? undefined : () => setShowJob(false)}
              />
            )}
          </div>
          <div id="action">
            <div className="line">
              <p id="why" role="alert">{problem || message}</p>
              {/* Trên điện thoại, nút nhấc khay của máy mô phỏng nằm khuất ở dưới */}
              {problem.startsWith('Cân thấy') && machine.config?.simulated && (
                <button type="button" className="link phone" onClick={() => document.getElementById('machine')!.scrollIntoView({ behavior: 'instant' })}>Tới khay</button>
              )}
            </div>
            <button type="button" id="go" className={mixing ? 'running' : ''} disabled={problem !== '' || sending} onClick={onGo}>
              {mixing ? 'Dừng' : sending ? 'Đang gửi lệnh' : `${showJob ? 'Pha lại' : 'Pha'} ${gram} g ${color.name ?? 'màu này'}`}
            </button>
          </div>
        </div>

        <div id="live">
          <SoLieu status={status} name={status && nameOf(status.label)} />
          <MayHinh
            machine={{ ...machine, online }}
            label={removeAccents(color.name ?? CUSTOM)}
            onButton={pressButton}
            onTray={(step) => api('POST', `devices/${device.id}/tray`, { step }).catch(showError)}
          />
        </div>

        <div id="ketQua">
          {showJob && status && (
            <div id="progress" className="card">
              <div id="grams">
                {NAMES.map((name, i) => (
                  <div key={name}>
                    <span>{name}</span>
                    <b>{oneDigit(status.gram[i])} / {oneDigit(status.target[i])} g</b>
                    <i style={bar(status.target[i] ? status.gram[i] / status.target[i] : 0)} />
                  </div>
                ))}
              </div>
              <h2>Khối lượng trong khay</h2>
              <BieuDo points={machine.points} goal={sum(status.target)} />
            </div>
          )}
          <section id="lichSu" className="card">
            <div className="line">
              <h2>Lịch sử của máy này</h2>
              <a href={`#/lich-su?device=${device.id}`}>Lọc và xuất CSV</a>
            </div>
            <div id="history" inert={mixing && online}>
              {batches.length === 0 && <p>Chưa có mẻ nào.</p>}
              {/* Bấm vào mẻ cũ để chọn lại đúng màu và cỡ đó */}
              {batches.map((batch) => (
                <button key={batch.commandId} type="button" className="batch" title="Chọn lại màu và cỡ này" onClick={() => reuse(batch)}>
                  <DongLichSu batch={batch} name={nameOf(batch.label)} />
                </button>
              ))}
            </div>
          </section>
        </div>

        <div id="nhatKy">
          <KhungNhatKy title="ESP32 console" lines={machine.logs.esp} />
          <KhungNhatKy title="MQTT gửi đi: server → ESP32" lines={machine.logs.down} className="down" />
          <KhungNhatKy title="MQTT nhận về: ESP32 → server" lines={machine.logs.up} className="up" />
        </div>
      </main>
    </>
  );
}

const bar = (done: number) => ({ '--done': Math.min(1, Math.max(0, done)) }) as React.CSSProperties;

function SoLieu({ status, name }: { status: Telemetry | null; name: string | null }) {
  const total = sum(status?.target ?? [0]);
  const pumped = sum(status?.gram ?? [0]);
  const tray = !status ? '–' : status.tray === 'MISSING' ? 'Chưa có khay' : `${oneDigit(Math.max(0, status.trayGram))} g`;
  return (
    <div id="metrics">
      <div className="card"><span>Trong khay</span><b>{tray}</b></div>
      <div className="card"><span>Mẻ hiện tại</span><b>{total ? `${name}, ${Math.round(total)} g` : 'Chưa có'}</b></div>
      <div className="card"><span>Đã bơm</span><b>{total ? `${oneDigit(pumped)} g` : '–'}</b><i id="mBar" style={bar(total ? pumped / total : 0)} /></div>
      <div className="card"><span>Mức màu</span><MucMau level={status?.level} /></div>
    </div>
  );
}

export function MucMau({ level }: { level?: Three }) {
  return (
    <div className="levels">
      {PAINTS.map((paint, i) => (
        <div key={i} title={NAMES[i]}>
          <i style={{ color: css(paint), ...bar((level?.[i] ?? 0) / 100) }} />
          <span className={level && level[i] < 0 ? 'bad' : ''} aria-label={`${NAMES[i]} ${levelText(level?.[i])}`}>{levelText(level?.[i])}</span>
        </div>
      ))}
    </div>
  );
}

function MauDaLuu(props: { recipes: Recipe[]; color: Color; onPick(color: Color): void; reload(): Promise<void> }) {
  const { recipes, color, onPick, reload } = props;
  const [naming, setNaming] = useState(false);
  const [name, setName] = useState('');
  const [error, setError] = useState('');
  const [asking, setAsking] = useState(false);
  const current = recipes.find((r) => r.name === color.name);

  async function save(event: FormEvent) {
    event.preventDefault();
    const text = name.trim();
    if (text === '') return;
    const taken = [CUSTOM, ...recipes.map((r) => r.name)].find((other) => sameName(other, text));
    if (taken) return setError(`Đã có tên "${taken}", hãy đặt tên khác.`);
    const [c, m, y] = recipeOf(color);
    try {
      await api('POST', 'recipes', { name: text, c, m, y });
      setNaming(false);
      onPick({ ...color, name: text });
      await reload();
    } catch (problem) {
      setError((problem as Error).message);
    }
  }
  async function remove() {
    setAsking(false);
    try {
      await api('DELETE', `recipes/${current!.id}`);
      onPick({ ...color, name: null });
      await reload();
    } catch (problem) {
      setError((problem as Error).message);
    }
  }

  return (
    <div id="saved">
      <div className="line">
        <h2>Màu đã lưu</h2>
        {!current && <button type="button" className="link" onClick={() => { setNaming(true); setName(''); setError(''); }}>Lưu màu này</button>}
        {current?.mine && <button type="button" className="link" onClick={() => setAsking(true)}>Xóa {current.name}</button>}
      </div>
      {naming ? (
        <form id="naming" onSubmit={save}>
          <input value={name} onChange={(event) => setName(event.target.value)} maxLength={16} placeholder="Tên màu" aria-label="Tên màu" autoFocus />
          <button>Lưu</button>
          <button type="button" onClick={() => setNaming(false)}>Hủy</button>
          <p id="nameError" role="alert">{error}</p>
        </form>
      ) : (
        <div id="recipes">
          {recipes.length === 0 && <p>Chưa có màu nào.</p>}
          {recipes.map(({ id, name, c, m, y }) => (
            <button
              key={id}
              type="button"
              title={name}
              aria-label={name}
              aria-pressed={name === color.name}
              className={name === color.name ? 'selected' : ''}
              style={{ background: css(rgbOf(fromRatio([c, m, y]))) }}
              onClick={() => onPick({ ...fromRatio([c, m, y]), name })}
            />
          ))}
        </div>
      )}
      {asking && <HoiLai question={`Xóa màu "${current?.name}" khỏi danh sách đã lưu?`} action="Xóa màu" onYes={remove} onNo={() => setAsking(false)} />}
    </div>
  );
}

function ChonCo({ gram, onChange }: { gram: number; onChange(gram: number): void }) {
  const [text, setText] = useState(String(gram));
  useEffect(() => setText((old) => (Number(old) === gram ? old : String(gram))), [gram]);
  return (
    <div id="sizes">
      <h2>Cỡ</h2>
      {[30, 100, 300].map((size) => (
        <button key={size} type="button" aria-pressed={gram === size} className={gram === size ? 'selected' : ''} onClick={() => onChange(size)}>{size}</button>
      ))}
      <input
        type="number" min="30" max="300" aria-label="Số gam, từ 30 đến 300"
        value={text}
        onClick={(event) => event.currentTarget.select()} // gõ là thay luôn số cũ
        onChange={(event) => { setText(event.target.value); onChange(Number(event.target.value)); }}
      />
      <span>g</span>
    </div>
  );
}

// Tiến độ của mẻ đang pha hoặc mẻ vừa xong
function TienDo(props: { status: Telemetry; name: string | null; seconds: number | null; onOther?: () => void }) {
  const { status, name, seconds, onOther } = props;
  const total = sum(status.target);
  const pumped = sum(status.gram);
  const pumping = PUMP_STATES.indexOf(status.state);

  // Các bước của mẻ này: bơm từng màu có dùng, rồi khuấy
  const steps = NAMES.map((paint, i) => ({
    text: 'Bơm ' + paint.toLowerCase(),
    used: status.target[i] > 0,
    active: i === pumping,
    done: status.gram[i] > status.target[i] * 0.7 && i !== pumping, // dừng giữa chừng thì chưa xong
  })).filter((step) => step.used);
  steps.push({ text: 'Khuấy', used: true, active: status.state === 'STIR', done: status.state === 'DONE' });

  let result = '';
  if (isMixing(status)) result = seconds === null ? '' : `Đã chạy ${seconds} giây`;
  if (status.state === 'DONE') result = `Đã pha ${oneDigit(pumped)} / ${oneDigit(total)} g.`;
  if (status.state === 'STOPPED') result = `Đã dừng ở ${oneDigit(pumped)} g. Mẻ sau sẽ bơm từ đầu.`;
  if (status.state === 'ERROR') result = `${errorText(status.error)}. ${errorAdvice(status.error)}`;

  return (
    <div id="job">
      <div className="compare">
        <div id="wanted" style={paintStyle(mixColor(status.target))}>{name ?? 'Màu đã chọn'}</div>
        <div id="tray" style={pumped > 0.1 ? paintStyle(mixColor(status.gram)) : undefined}>
          {pumped > 0.1 ? 'Trong khay (ước lượng)' : 'Trong khay'}
        </div>
      </div>
      <p id="jobGram"><b>{oneDigit(pumped)}</b> / {oneDigit(total)} g</p>
      <ol id="steps">
        {steps.map((step) => <li key={step.text} className={step.active ? 'active' : step.done ? 'done' : ''}>{step.text}</li>)}
      </ol>
      <p>{result}</p>
      {onOther && <button type="button" id="other" onClick={onOther}>Chọn màu khác</button>}
    </div>
  );
}

function KhungNhatKy({ title, lines, className = '' }: { title: string; lines: LogLine[]; className?: string }) {
  const box = useRef<HTMLPreElement>(null);
  const atEnd = useRef(true); // đang cuộn lên đọc dòng cũ thì không kéo xuống
  useEffect(() => {
    if (atEnd.current) box.current!.scrollTop = box.current!.scrollHeight;
  }, [lines]);
  return (
    <section className="card">
      <h2>{title}</h2>
      <pre
        ref={box}
        className={className}
        tabIndex={0}
        aria-label={title}
        onScroll={({ currentTarget: b }) => (atEnd.current = b.scrollHeight - b.scrollTop - b.clientHeight < 30)}
      >
        {lines.map((line) => <div key={line.id}>{line.time} {line.topic && <b>{line.topic}</b>} {line.text}</div>)}
      </pre>
    </section>
  );
}
