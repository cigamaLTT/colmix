const $ = (id) => document.getElementById(id);
const COLORS = [
  ['Xanh lơ', 'var(--c)'],
  ['Hồng', 'var(--m)'],
  ['Vàng', 'var(--y)'],
];
const STATES = {
  IDLE: 'Sẵn sàng',
  CHECK: 'Kiểm tra mức màu',
  TARE: 'Trừ bì',
  PUMP_C: 'Đang bơm xanh lơ',
  PUMP_M: 'Đang bơm hồng',
  PUMP_Y: 'Đang bơm vàng',
  SETTLE: 'Chờ cân ổn định',
  STIR: 'Đang khuấy',
  DONE: 'Hoàn thành',
  STOPPED: 'Đã dừng',
  ERROR: 'Lỗi',
  POWER_LOSS: 'Mất điện giữa mẻ',
};
const ERRORS = {
  'Thieu mau C': 'Thiếu màu xanh lơ',
  'Thieu mau M': 'Thiếu màu hồng',
  'Thieu mau Y': 'Thiếu màu vàng',
  'Nghet ong/het mau': 'Nghẹt ống hoặc hết màu',
};
const REST = ['IDLE', 'DONE', 'STOPPED', 'ERROR'];
// Tạo nhanh một phần tử HTML
const el = (tag, text, cls) =>
  Object.assign(document.createElement(tag), { textContent: text ?? '', className: cls ?? '' });
let online = false,
  running = false;

async function api(method, path, body) {
  const r = await fetch('/api/' + path, { method, body: body && JSON.stringify(body) });
  if (!r.ok) {
    $('error').textContent = await r.text();
    throw new Error(path);
  }
  return r.json();
}

// ---- Công thức ----
const sliders = ['c', 'm', 'y'].map($);
// Đổi 3 thanh trượt thành phần trăm có tổng bằng 100
function percents() {
  const v = sliders.map((s) => +s.value),
    sum = v[0] + v[1] + v[2];
  return v.map((x) => (sum ? (x / sum) * 100 : 0));
}
function refresh() {
  const p = percents(),
    top = Math.max(...p) || 1;
  sliders.forEach((s, i) => (s.nextElementSibling.value = Math.round(p[i]) + '%'));
  const [c, m, y] = p.map((x) => (x / top) * 0.9);
  $('swatch').style.background = `rgb(${255 * (1 - c)}, ${255 * (1 - m)}, ${255 * (1 - y)})`;
  $('mix').disabled = !online || running || !percents().some((x) => x);
  $('stop').disabled = !online;
}
sliders.forEach((s) => (s.oninput = refresh));

async function loadRecipes() {
  $('recipes').replaceChildren(
    ...(await api('GET', 'recipes')).map((r) => {
      const box = el('span'),
        pick = el('button', r.name, 'pick'),
        del = el('button', '×', 'del');
      pick.onclick = () => {
        sliders[0].value = r.c;
        sliders[1].value = r.m;
        sliders[2].value = r.y;
        $('name').value = r.name;
        refresh();
      };
      del.title = 'Xóa ' + r.name;
      del.onclick = async () => {
        await api('DELETE', 'recipes/' + r.id);
        loadRecipes();
      };
      box.append(pick, del);
      return box;
    }),
  );
}
$('save').onclick = async () => {
  const [c, m, y] = percents();
  await api('POST', 'recipes', { name: $('name').value, c, m, y });
  loadRecipes();
};
$('mix').onclick = () => {
  const [c, m, y] = percents();
  // LCD không hiện được dấu tiếng Việt
  const label = $('name')
    .value.normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/đ/g, 'd')
    .replace(/Đ/g, 'D');
  api('POST', 'mix', { label, c, m, y, totalGram: +$('total').value });
};
$('stop').onclick = () => api('POST', 'stop');

// ---- Trạng thái ----
// Tạo 3 thanh C, M, Y trong khung `box`. Trả về 3 hàm để cập nhật từng thanh.
function bars(box) {
  return COLORS.map(([name, color]) => {
    const row = el('div', '', 'bar'),
      track = el('div', '', 'track'),
      fill = el('div', '', 'fill'),
      num = el('div', '–', 'num');
    fill.style.background = color;
    track.append(fill);
    row.append(el('div', name), track, num);
    $(box).append(row);
    return (percent, text) => {
      fill.style.width = Math.min(100, percent) + '%';
      num.textContent = text;
    };
  });
}
const progress = bars('progress'),
  levels = bars('levels');

// Hiện trạng thái ESP32 vừa gửi lên
function showStatus(s) {
  running = !REST.includes(s.state);
  $('label').textContent = s.label ? '· ' + s.label : '';
  $('state').textContent = STATES[s.state];
  $('error').textContent = s.error ? '⚠ ' + ERRORS[s.error] : '';
  progress.forEach((set, i) =>
    set(
      s.target[i] ? (s.gram[i] / s.target[i]) * 100 : 0,
      `${s.gram[i].toFixed(1)} / ${s.target[i].toFixed(0)} g`,
    ),
  );
  if (s.level) levels.forEach((set, i) => set(s.level[i], s.level[i] + '%'));
  if (s.weight !== undefined) addPoint(s);
  refresh();
}

// ---- Biểu đồ khối lượng ----
let points = []; // mỗi điểm là [giây, gam]
let chartId = null; // mẻ đang vẽ; sang mẻ mới thì vẽ lại từ đầu
let t0 = 0;
function addPoint(s) {
  if (s.commandId !== chartId) {
    chartId = s.commandId;
    points = [];
    t0 = Date.now();
  }
  if (!running) return;
  points.push([(Date.now() - t0) / 1000, Math.max(0, s.weight)]);
  draw();
}
let scale;
// Vẽ lại toàn bộ biểu đồ bằng SVG. X, Y đổi giây/gam thành tọa độ trên màn hình.
function draw() {
  const W = $('chart').clientWidth,
    H = 190,
    L = 36,
    B = 22,
    T = 10;
  const maxT = Math.max(30, points.at(-1)[0]),
    maxW = Math.max(50, ...points.map((p) => p[1])) * 1.1;
  const X = (t) => L + (t / maxT) * (W - L - 10),
    Y = (w) => H - B - (w / maxW) * (H - B - T);
  scale = { X, maxT, L, W };
  const step = maxW > 200 ? 100 : maxW > 100 ? 50 : 25;
  let g = '';
  for (let w = 0; w < maxW; w += step)
    g += `<line x1="${L}" x2="${W}" y1="${Y(w)}" y2="${Y(w)}" stroke="var(--line)"/><text x="${L - 6}" y="${Y(w) + 4}" text-anchor="end">${w}</text>`;
  for (let i = 0; i <= 3; i++)
    g += `<text x="${X((maxT * i) / 3)}" y="${H - 4}" text-anchor="${i == 3 ? 'end' : 'middle'}">${Math.round((maxT * i) / 3)}</text>`;
  $('chart').innerHTML =
    `<g fill="var(--muted)" font-size="12">${g}</g><polyline fill="none" stroke="var(--accent)" stroke-width="2" stroke-linejoin="round" points="${points.map((p) => X(p[0]) + ',' + Y(p[1])).join(' ')}"/><line id="cross" y1="${T}" y2="${H - B}" stroke="var(--muted)" visibility="hidden"/>`;
}
$('chart').onmousemove = (e) => {
  if (!points.length) return;
  const t = ((e.offsetX - scale.L) / (scale.W - scale.L - 10)) * scale.maxT;
  const p = points.reduce((a, b) => (Math.abs(b[0] - t) < Math.abs(a[0] - t) ? b : a)),
    x = scale.X(p[0]);
  $('cross').setAttribute('x1', x);
  $('cross').setAttribute('x2', x);
  $('cross').setAttribute('visibility', 'visible');
  $('tip').textContent = `${p[1].toFixed(1)} g lúc ${p[0].toFixed(0)} s`;
  $('tip').style.display = 'block';
  $('tip').style.left = Math.min(x + 8, scale.W - 120) + 'px';
  $('tip').style.top = '30px';
};
$('chart').onmouseleave = () => {
  $('tip').style.display = 'none';
  $('cross')?.setAttribute('visibility', 'hidden');
};

// ---- Lịch sử ----
async function loadHistory() {
  $('history').replaceChildren(
    ...(await api('GET', 'batches')).map((b) => {
      const tr = el('tr'),
        result = b.error
          ? '⚠ ' + ERRORS[b.error]
          : (b.state === 'DONE' ? '✓ ' : '■ ') + STATES[b.state];
      tr.append(
        el('td', b.finishedAt),
        el('td', b.label),
        el('td', result),
        ...b.gram.map((g, i) =>
          el(
            'td',
            `${b.state === 'POWER_LOSS' ? '?' : g.toFixed(1)} / ${b.target[i].toFixed(0)}`,
            'num',
          ),
        ),
      );
      return tr;
    }),
  );
}

// ---- Nhận dữ liệu trực tiếp, mất kết nối thì 2 giây sau nối lại ----
function connect() {
  const ws = new WebSocket(location.origin.replace('http', 'ws') + '/ws');
  ws.onmessage = (e) => {
    const { type, data } = JSON.parse(e.data);
    if (type === 'telemetry') showStatus(data);
    if (type === 'result') loadHistory();
    if (type === 'status') {
      online = data === 'online';
      $('online').textContent = online ? '● ESP32 trực tuyến' : '○ ESP32 ngoại tuyến';
      refresh();
    }
  };
  ws.onclose = () => {
    online = false;
    $('online').textContent = '○ Mất kết nối server';
    refresh();
    setTimeout(connect, 2000);
  };
}
loadRecipes();
loadHistory();
refresh();
connect();
