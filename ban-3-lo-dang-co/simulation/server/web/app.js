/*
  Giao diện máy pha màu. Thứ tự trong file:
    1. Hằng số và hàm nhỏ     2. Đổi vị trí trên bảng màu thành tỉ lệ pha
    3. Chọn màu               4. Màu đã lưu
    5. Chọn cỡ, bấm pha       6. Hình cái máy
    7. Biểu đồ                8. Lịch sử
    9. Vẽ lại trang           10. Nhận dữ liệu từ server
*/

// ==================== 1. HẰNG SỐ VÀ HÀM NHỎ ====================

// Mảng 3 phần tử luôn theo thứ tự: T (xanh trời), D (màu da), L (xanh lá cây).
// Số đo ba màu và cách tính màu khi trộn (PAINTS, mixColor) nằm trong pha-mau.js.
const NAMES = ['Xanh trời', 'Màu da', 'Xanh cây'];
const STATES = {
  IDLE: 'Sẵn sàng',
  CHECK: 'Kiểm tra mức màu',
  TARE: 'Trừ bì',
  PUMP_T: 'Đang bơm xanh trời',
  PUMP_D: 'Đang bơm màu da',
  PUMP_L: 'Đang bơm xanh cây',
  SETTLE: 'Chờ cân ổn định',
  STIR: 'Đang khuấy',
  DONE: 'Hoàn thành',
  STOPPED: 'Đã dừng',
  ERROR: 'Có lỗi',
  POWER_LOSS: 'Mất điện giữa mẻ',
};
const ERRORS = {
  'Thieu xanh troi': 'Thiếu xanh trời',
  'Thieu mau da': 'Thiếu màu da',
  'Thieu xanh cay': 'Thiếu xanh cây',
  'Nghet ong/het mau': 'Nghẹt ống hoặc hết màu',
};
const PUMP_STATES = ['PUMP_T', 'PUMP_D', 'PUMP_L'];
const REST_STATES = ['IDLE', 'DONE', 'STOPPED', 'ERROR'];

// Hai số này phải giống trong sketch.ino, để báo thiếu màu trước khi bấm pha
const GRAM_PER_PERCENT = 7.8;
const RESERVE_GRAM = 50;

const $ = (id) => document.getElementById(id);
const sum = (list) => list.reduce((a, b) => a + b, 0);
const css = (rgb) => `rgb(${rgb.map(Math.round).join(' ')})`;
const oneDigit = (gram) => gram.toFixed(1).replace('.', ',');

// Tạo nhanh một phần tử HTML
function el(tag, className, text) {
  const node = document.createElement(tag);
  node.className = className;
  node.textContent = text ?? '';
  return node;
}
function newButton(text) {
  const button = el('button', '', text);
  button.type = 'button';
  return button;
}

// Chữ đen hay trắng thì dễ đọc hơn trên nền này
function textColor(rgb) {
  const [r, g, b] = rgb.map((v) => (v / 255) ** 2.2);
  return 0.21 * r + 0.72 * g + 0.07 * b > 0.18 ? '#111' : '#fff';
}
function paintBox(box, rgb, text) {
  box.style.background = css(rgb);
  box.style.color = textColor(rgb);
  box.textContent = text;
}

// LCD của máy không hiện được dấu tiếng Việt
function removeAccents(text) {
  return text
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/đ/g, 'd')
    .replace(/Đ/g, 'D');
}

async function api(method, path, body) {
  message = '';
  const response = await fetch('/api/' + path, { method, body: body && JSON.stringify(body) });
  if (!response.ok) {
    message = await response.text();
    render();
    throw new Error(message);
  }
  return response.json();
}

// ==================== 2. ĐỔI VỊ TRÍ TRÊN BẢNG MÀU THÀNH TỈ LỆ PHA ====================

// Một màu được chọn theo hai hướng của bảng vuông:
//   green từ 0 (toàn xanh trời) đến 1 (toàn xanh lá cây), theo chiều ngang
//   pale  từ 0 (không có màu da, đậm nhất) đến 1 (toàn màu da, nhạt nhất), theo chiều dọc
const toRatio = ({ green, pale }) => [(1 - green) * (1 - pale) * 100, pale * 100, green * (1 - pale) * 100];

// Chiều ngược lại, dùng cho màu đã lưu và lịch sử
function fromRatio([t, d, l]) {
  return { green: t + l > 0 ? l / (t + l) : 0.5, pale: d / 100 };
}

// Tỉ lệ gửi cho máy: phần dưới 2% thì bỏ, còn lại làm tròn cho tổng đúng bằng 100.
// (So với 1.99 vì phép chia có thể cho ra 1.9999.)
// Ô màu trên trang cũng tô theo tỉ lệ này, nên thấy màu nào thì máy pha đúng màu đó.
function recipeOf(color) {
  const parts = toRatio(color).map((part) => (part < 1.99 ? 0 : part));
  const total = sum(parts);
  const recipe = parts.map((part) => Math.round((part / total) * 100));
  recipe[recipe.indexOf(Math.max(...recipe))] += 100 - sum(recipe);
  return recipe;
}
const rgbOf = (color) => mixColor(recipeOf(color));

// ==================== 3. CHỌN MÀU ====================

// Màu và cỡ đang chọn, nhớ lại sau khi tải lại trang. Màu chưa lưu thì name là null.
const CUSTOM = 'Tự chọn';
const remembered = JSON.parse(localStorage.getItem('gouache'));
let color = remembered?.color ?? { ...fromRatio([35, 30, 35]), name: 'Xanh ngọc' };
let gram = remembered?.gram ?? 100;
const past = []; // các màu đã chọn trước đó, để hoàn tác

const sameColor = (a, b) => String(recipeOf(a)) === String(recipeOf(b));
// Đổi màu và nhớ màu cũ để hoàn tác
function setColor(next) {
  if (!sameColor(color, next)) past.push(color);
  showColor(next);
}
function showColor(next) {
  color = next;
  message = '';
  render();
}
function selectColor(name, ratio) {
  setColor({ ...fromRatio(ratio), name });
}
function undo() {
  if (past.length) showColor(past.pop());
}

// Chỉnh một bước, dừng ở hai đầu
const clamp = (value) => Math.min(1, Math.max(0, value));
function shift({ green, pale }, greenSteps, paleSteps) {
  return { green: clamp(green + greenSteps * 0.1), pale: clamp(pale + paleSteps * 0.1), name: null };
}

// Bảng màu: x, y từ 0 đến 1 tính từ góc trên bên trái. Xanh trời ở trái, xanh cây ở phải, màu da ở trên.
const colorAt = (x, y) => ({ green: clamp(x), pale: clamp(1 - y), name: null });
function drawPalette() {
  const size = $('palette').width;
  const context = $('palette').getContext('2d');
  const image = context.createImageData(size, size);
  for (let y = 0; y < size; y++) {
    for (let x = 0; x < size; x++) {
      image.data.set([...mixColor(toRatio(colorAt(x / size, y / size))), 255], (y * size + x) * 4);
    }
  }
  context.putImageData(image, 0, 0);
}
function pickColor(event) {
  const box = $('field').getBoundingClientRect();
  const x = (event.clientX - box.left) / box.width;
  const y = (event.clientY - box.top) / box.height;
  showColor(colorAt(x, y));
}
let beforeDrag = color; // kéo một lần là một bước hoàn tác, dù đi qua bao nhiêu màu
$('field').onpointerdown = (event) => {
  $('field').setPointerCapture(event.pointerId); // kéo ra ngoài vẫn theo dõi được
  beforeDrag = color;
  pickColor(event);
};
$('field').onpointermove = (event) => {
  if (event.buttons) pickColor(event);
};
$('field').onlostpointercapture = () => {
  if (!sameColor(beforeDrag, color)) past.push(beforeDrag);
  render();
};
const KEYS = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, 1], ArrowDown: [0, -1] };
$('field').onkeydown = (event) => {
  if (!KEYS[event.key]) return;
  event.preventDefault();
  setColor(shift(color, ...KEYS[event.key]));
};
$('undo').onclick = undo;
document.addEventListener('keydown', (event) => {
  if (!(event.ctrlKey || event.metaKey) || event.key !== 'z') return;
  if (event.target.tagName === 'INPUT' || showJob) return; // trong ô nhập thì để trình duyệt tự hoàn tác chữ
  event.preventDefault();
  undo();
});

// Hai dải chỉnh tinh, mỗi dải 5 ô
function newChips(boxId, toNext) {
  return [0, 1, 2, 3, 4].map((i) => {
    const cell = newButton('');
    cell.tabIndex = -1; // bàn phím dùng mũi tên trên bảng màu, khỏi Tab qua 10 ô
    cell.onclick = () => {
      if (cell.step !== 0) setColor(toNext(cell.step));
    };
    cell.draw = (step) => {
      cell.step = step;
      cell.style.background = css(rgbOf(step === 0 ? color : toNext(step)));
      cell.className = step === 0 ? 'chosen' : '';
    };
    $(boxId).append(cell);
    return cell;
  });
}
const greenChips = newChips('greenChips', (step) => shift(color, step, 0));
const paleChips = newChips('paleChips', (step) => shift(color, 0, step));

function renderPicker() {
  const ratio = recipeOf(color);
  paintBox($('now'), rgbOf(color), color.name ?? 'Đang chọn');
  $('undo').disabled = past.length === 0;
  $('ratio').textContent = NAMES.map((name, i) => `${name} ${ratio[i]}%`).join(' · ');
  $('field').ariaLabel =
    'Bảng màu. Mũi tên trái phải đổi xanh dương hay xanh lá, lên xuống đổi nhạt hay đậm. ' + $('ratio').textContent;

  // Gần mép bảng thì khung chọn dịch về đầu dải, để dải luôn đủ 5 ô
  const drawChips = (chips, value) => {
    const up = Math.round((1 - value) * 10); // còn tăng được mấy bước
    const down = Math.round(value * 10);
    const first = Math.max(-down, Math.min(-2, up - 4));
    chips.forEach((cell, i) => cell.draw(first + i));
  };
  drawChips(greenChips, color.green);
  drawChips(paleChips, color.pale);
  $('tune').style.setProperty('--mark', textColor(rgbOf(color)));

  // Toàn màu da thì không còn xanh nào để chỉnh
  const skinOnly = color.pale > 0.95;
  $('tune').hidden = skinOnly;
  $('skinNote').hidden = !skinOnly;

  $('marker').style.left = color.green * 100 + '%';
  $('marker').style.top = (1 - color.pale) * 100 + '%';
  $('marker').style.background = css(rgbOf(color));
}

// ==================== 4. MÀU ĐÃ LƯU ====================

let recipes = [];

const sameName = (a, b) => removeAccents(a).toLowerCase() === removeAccents(b).toLowerCase();

// Máy gửi về "Xanh la", tìm lại tên có dấu "Xanh lá" trong danh sách
function fullName(label) {
  if (sameName(label, CUSTOM)) return null;
  return recipes.find((r) => sameName(r.name, label))?.name ?? label;
}

async function loadRecipes() {
  recipes = await api('GET', 'recipes');
  const tiles = recipes.map(({ name, t, d, l }) => {
    const tile = newButton('');
    tile.title = name;
    tile.ariaLabel = name;
    tile.style.background = css(rgbOf(fromRatio([t, d, l])));
    tile.onclick = () => selectColor(name, [t, d, l]);
    return tile;
  });
  if (tiles.length === 0) tiles.push(el('p', '', 'Chưa có màu nào.'));
  $('recipes').replaceChildren(...tiles);
  if (color.name) color.name = fullName(color.name);
  render();
}

function openNaming(open) {
  $('naming').hidden = !open;
  $('recipes').hidden = open;
  $('name').value = '';
  $('nameError').textContent = '';
  if (open) $('name').focus();
}
$('save').onclick = () => openNaming(true);
$('cancel').onclick = () => openNaming(false);
$('naming').onsubmit = async (event) => {
  event.preventDefault();
  const name = $('name').value.trim();
  if (name === '') return;
  const taken = [CUSTOM, ...recipes.map((r) => r.name)].find((other) => sameName(other, name));
  if (taken) {
    $('nameError').textContent = `Đã có tên "${taken}", hãy đặt tên khác.`;
    return;
  }
  const ratio = recipeOf(color);
  await api('POST', 'recipes', { name, t: ratio[0], d: ratio[1], l: ratio[2] });
  openNaming(false);
  selectColor(name, ratio);
  loadRecipes();
};
$('remove').onclick = async () => {
  if (!confirm(`Xóa màu "${color.name}" khỏi danh sách đã lưu?`)) return;
  await api('DELETE', 'recipes/' + recipes.find((r) => r.name === color.name).id);
  selectColor(null, recipeOf(color));
  loadRecipes();
};

function renderRecipes() {
  const saved = recipes.some((r) => r.name === color.name);
  $('save').hidden = saved;
  $('remove').hidden = !saved;
  $('remove').textContent = `Xóa ${color.name}`;
  recipes.forEach((recipe, i) => {
    $('recipes').children[i].classList.toggle('selected', recipe.name === color.name);
  });
}

// ==================== 5. CHỌN CỠ, BẤM PHA ====================

let connected = false; // trang nối được tới server
let online = false; // ESP32 nối được tới broker
let status = null; // trạng thái ESP32 gửi lên gần nhất
let showJob = false; // bảng bên phải đang hiện tiến độ mẻ pha thay cho phần chọn màu
let sending = false; // đã bấm Pha, chờ máy bắt đầu
let message = ''; // lời nhắn từ lần bấm gần nhất

const isMixing = () => status !== null && !REST_STATES.includes(status.state);

function setGram(value) {
  gram = value;
  message = '';
  render();
}
const sizeButtons = [...document.querySelectorAll('#sizes button')];
sizeButtons.forEach((button) => {
  button.onclick = () => {
    $('gram').value = button.textContent;
    setGram(Number(button.textContent));
  };
});
$('gram').value = gram;
$('gram').onclick = () => $('gram').select(); // gõ là thay luôn số cũ
$('gram').oninput = () => setGram(Number($('gram').value));

// Lý do chưa pha được, hoặc chuỗi rỗng nếu pha được
function findProblem() {
  if (!connected) return 'Mất kết nối tới server, đang thử lại.';
  if (!online && isMixing()) return 'Máy có thể vẫn đang pha, bấm DỪNG trên máy.';
  if (!online) return 'Máy ngoại tuyến. Bật ESP32 (Wokwi) rồi đợi kết nối.';
  if (isMixing()) return '';
  if (!(gram >= 30 && gram <= 300)) return 'Nhập số gam từ 30 đến 300.';
  const recipe = recipeOf(color);
  for (let i = 0; i < 3; i++) {
    const need = (gram * recipe[i]) / 100;
    const available = Math.max(0, (status?.level[i] ?? 100) * GRAM_PER_PERCENT - RESERVE_GRAM);
    if (need > available) {
      return `Không đủ ${NAMES[i].toLowerCase()}: cần ${Math.round(need)} g, bơm được ${Math.floor(available)} g.`;
    }
  }
  return '';
}

// Nút lớn: lúc rảnh là Pha, lúc đang pha là Dừng
$('go').onclick = async () => {
  if (isMixing()) {
    await api('POST', 'stop');
    message = 'Đã gửi lệnh dừng.';
    render();
    return;
  }
  sending = true;
  render();
  setTimeout(() => {
    if (!sending) return;
    sending = false;
    message = 'Máy chưa trả lời, hãy bấm lại.';
    render();
  }, 8000);
  const [t, d, l] = recipeOf(color);
  await api('POST', 'mix', { label: removeAccents(color.name ?? CUSTOM), t, d, l, totalGram: gram });
};
$('other').onclick = () => {
  showJob = false;
  render();
};

// Tiến độ của mẻ đang pha hoặc mẻ vừa xong
function renderJob() {
  const total = sum(status.target);
  const pumped = sum(status.gram);
  paintBox($('wanted'), mixColor(status.target), fullName(status.label) ?? 'Màu đã chọn');
  $('tray').style = '';
  $('tray').textContent = 'Trong khay';
  if (pumped > 0.1) paintBox($('tray'), mixColor(status.gram), 'Trong khay (ước lượng)');
  $('jobGram').replaceChildren(el('b', '', oneDigit(pumped)), ` / ${oneDigit(total)} g`);

  // Các bước của mẻ này: bơm từng màu có dùng, rồi khuấy
  const pumping = PUMP_STATES.indexOf(status.state);
  const steps = NAMES.map((name, i) => ({
    text: 'Bơm ' + name.toLowerCase(),
    used: status.target[i] > 0,
    active: i === pumping,
    done: status.gram[i] > status.target[i] * 0.7 && i !== pumping, // dừng giữa chừng thì chưa xong
  })).filter((step) => step.used);
  steps.push({ text: 'Khuấy', active: status.state === 'STIR', done: status.state === 'DONE' });
  $('steps').replaceChildren(
    ...steps.map((step) => el('li', step.active ? 'active' : step.done ? 'done' : '', step.text)),
  );

  const seconds = Math.round((Date.now() - startTime) / 1000);
  if (isMixing()) $('result').textContent = online ? `Đã chạy ${seconds} giây` : '';
  if (status.state === 'DONE') $('result').textContent = `Đã pha ${oneDigit(pumped)} / ${oneDigit(total)} g.`;
  if (status.state === 'STOPPED') {
    $('result').textContent = `Đã dừng ở ${oneDigit(pumped)} g. Pha lại sẽ bơm từ đầu.`;
  }
  if (status.state === 'ERROR') {
    const isClog = status.error === 'Nghet ong/het mau';
    $('result').textContent =
      ERRORS[status.error] + (isClog ? '. Kiểm tra ống và bình rồi pha lại.' : '. Châm thêm rồi pha lại.');
  }
  $('other').hidden = isMixing() && online;
}

// ==================== 6. HÌNH CÁI MÁY ====================

// Hình 3D nằm trong may-hinh.js. Ở đây chỉ báo cho nó biết máy đang làm gì.
let machine = null;
import('./may-hinh.js').then((module) => {
  machine = module;
  machine.onButton(pressButton);
  machine.setXray($('xray').checked);
  render();
});
$('xray').onchange = () => machine?.setXray($('xray').checked);
$('full').onclick = () => (document.fullscreenElement ? document.exitFullscreen() : $('machine').requestFullscreen());
document.addEventListener('fullscreenchange', () => {
  $('full').textContent = document.fullscreenElement ? 'Thu nhỏ' : 'Phóng to';
});

// Ba nút trên thân máy: xanh dương đổi màu, xanh lá bắt đầu, đỏ dừng
function pressButton(name) {
  const mixing = isMixing();
  if (name === 'stop' && mixing) $('go').click();
  if (name === 'start' && !mixing) $('go').click();
  if (name === 'next' && !mixing && !sending && recipes.length) {
    const next = recipes[(recipes.findIndex((recipe) => recipe.name === color.name) + 1) % recipes.length];
    showJob = false;
    selectColor(next.name, [next.t, next.d, next.l]);
  }
}

const gramTexts = NAMES.map((name) => {
  const box = el('div', '');
  const value = el('b', '');
  const bar = el('i', '');
  box.append(el('span', '', name), value, bar);
  $('grams').append(box);
  return { value, bar };
});

let lastRise = 0; // lần cuối thấy số gam tăng, để biết ống có đang chảy không

function renderMachine() {
  const gram = status?.gram ?? [0, 0, 0];
  const target = status?.target ?? [0, 0, 0];
  gramTexts.forEach(({ value, bar }, i) => {
    const done = target[i] ? Math.min(1, gram[i] / target[i]) : 0;
    value.textContent = `${oneDigit(gram[i])} / ${oneDigit(target[i])} g`;
    bar.style.setProperty('--done', done);
  });

  if (!machine) return;
  if (!status) return machine.writeLcd(['May pha mau', 'Cho ESP32...']);
  const { goal } = machine;
  goal.pump = online ? PUMP_STATES.indexOf(status.state) : -1;
  goal.flowing = Date.now() - lastRise < 1500;
  goal.stirring = online && status.state === 'STIR';
  goal.gram = gram;
  if (sum(gram) > 0) goal.color = mixColor(gram);
  // Cảm biến mô phỏng chỉnh bằng tay nên không tự tụt. Hình trừ thêm phần đã bơm của mẻ này.
  goal.level = status.level.map((level, i) => Math.max(0, level - gram[i] / GRAM_PER_PERCENT));

  // Cùng nội dung với LCD thật
  const name = isMixing() ? status.label : removeAccents(color.name ?? CUSTOM);
  machine.writeLcd([
    `${name.slice(0, 11).padEnd(11)} ${online ? 'ONLINE' : 'OFFLINE'}`,
    status.error || status.state,
    `T${gram[0].toFixed(0)} D${gram[1].toFixed(0)} L${gram[2].toFixed(0)} g`,
    `Muc ${status.level.join('/')}%`,
  ]);
}

// ==================== 7. BIỂU ĐỒ ====================

let points = []; // mỗi điểm: {time (giây), gram, color (0..2, hoặc -1 nếu không bơm)}
let chartJob = null; // mẻ đang vẽ; sang mẻ mới thì vẽ lại từ đầu
let startTime = 0;
let toX; // đổi giây thành tọa độ ngang, dùng chung với phần rê chuột

function addPoint() {
  if (!online || !isMixing()) return;
  if (status.commandId !== chartJob) {
    chartJob = status.commandId;
    points = [];
    // Nhớ giờ bắt đầu, để tải lại trang giữa mẻ thì đồng hồ vẫn đúng
    const saved = JSON.parse(localStorage.getItem('jobStart'));
    startTime = saved?.id === chartJob ? saved.time : Date.now();
    localStorage.setItem('jobStart', JSON.stringify({ id: chartJob, time: startTime }));
  }
  points.push({
    time: (Date.now() - startTime) / 1000,
    gram: Math.max(0, status.weight),
    color: PUMP_STATES.indexOf(status.state),
  });
  drawChart();
}

function drawChart() {
  const width = $('chart').clientWidth;
  const left = 40;
  const right = width - 12;
  const top = 14;
  const bottom = 170;

  const goal = sum(status?.target ?? [0, 0, 0]);
  const maxTime = Math.max(30, points.at(-1)?.time ?? 0);
  const maxGram = Math.max(50, goal, ...points.map((p) => p.gram)) * 1.15;
  toX = (time) => left + (time / maxTime) * (right - left);
  const toY = (gram) => bottom - (gram / maxGram) * (bottom - top);

  let svg = '';
  const step = maxGram > 200 ? 100 : maxGram > 80 ? 50 : 20;
  for (let gram = 0; gram < maxGram; gram += step) {
    svg += `<line class="grid" x1="${left}" x2="${right}" y1="${toY(gram)}" y2="${toY(gram)}" />
      <text x="${left - 8}" y="${toY(gram) + 5}" text-anchor="end">${gram}</text>`;
  }
  for (const time of [0, maxTime / 3, (maxTime * 2) / 3, maxTime]) {
    const anchor = time === maxTime ? 'end' : 'middle';
    svg += `<text x="${toX(time)}" y="${bottom + 22}" text-anchor="${anchor}">${Math.round(time)} s</text>`;
  }

  // Tô phần dưới đường theo màu đang bơm lúc đó, xám là lúc chờ cân hoặc khuấy
  for (let i = 1; i < points.length; i++) {
    const a = points[i - 1];
    const b = points[i];
    const color = b.color >= 0 ? css(PAINTS[b.color]) : '#979795';
    svg += `<path fill="${color}" d="M${toX(a.time)} ${bottom}V${toY(a.gram)}L${toX(b.time) + 0.5} ${toY(b.gram)}V${bottom}Z" />`;
  }
  if (points.length > 0) {
    const line = points.map((p) => `${toX(p.time)},${toY(p.gram)}`).join(' ');
    svg += `<line class="goal" x1="${left}" x2="${right}" y1="${toY(goal)}" y2="${toY(goal)}" />
      <text x="${left + 6}" y="${toY(goal) - 6}">cần ${goal.toFixed(0)} g</text>
      <polyline class="curve" points="${line}" />`;
  }
  $('chart').innerHTML = svg + `<line id="cross" y1="${top}" y2="${bottom}" />`;
}

// Rê chuột vào biểu đồ thì hiện số gam lúc đó
$('chart').onpointermove = (event) => {
  if (points.length === 0) return;
  const distance = (p) => Math.abs(toX(p.time) - event.offsetX);
  const nearest = points.reduce((a, b) => (distance(b) < distance(a) ? b : a));
  const x = toX(nearest.time);
  $('cross').setAttribute('x1', x);
  $('cross').setAttribute('x2', x);
  $('cross').style.display = 'block';
  $('tip').textContent = `${oneDigit(nearest.gram)} g lúc ${nearest.time.toFixed(0)} s`;
  $('tip').style.display = 'block';
  $('tip').style.left = Math.min(x + 8, $('chart').clientWidth - 130) + 'px';
};
$('chart').onpointerleave = () => {
  $('cross').style.display = 'none';
  $('tip').style.display = 'none';
};
new ResizeObserver(drawChart).observe($('chart'));

// ==================== 8. LỊCH SỬ ====================

async function loadHistory() {
  const batches = await api('GET', 'batches');
  const rows = batches.map((batch) => {
    const good = batch.state === 'DONE';
    const result = batch.error ? ERRORS[batch.error] : STATES[batch.state];
    const total = Math.round(sum(batch.target));
    const name = fullName(batch.label);

    // Chỉ ghi những màu mẻ này có dùng. Mất điện thì không biết đã bơm bao nhiêu.
    const amounts = NAMES.map((paint, i) => {
      const pumped = batch.state === 'POWER_LOSS' ? '?' : oneDigit(batch.gram[i]);
      return `${paint} ${pumped}/${oneDigit(batch.target[i])}`;
    }).filter((_, i) => batch.target[i] > 0);

    // Bấm vào mẻ cũ để chọn lại đúng màu và cỡ đó
    const row = newButton('');
    row.className = 'batch';
    row.title = 'Chọn lại màu và cỡ này';
    row.onclick = () => {
      showJob = false;
      $('gram').value = total;
      setGram(total);
      selectColor(name, batch.target.map((part) => (part / total) * 100));
      scrollTo({ top: 0, behavior: 'smooth' });
    };

    const dot = el('i', '');
    dot.style.background = css(mixColor(batch.target));
    row.append(
      dot,
      el('b', '', `${name ?? CUSTOM}, ${total} g`),
      el('span', good ? 'result' : 'result bad', (good ? '✓ ' : '✕ ') + result),
      el('span', 'amounts', amounts.join(', ')),
      el('time', '', batch.finishedAt),
    );
    return row;
  });
  if (rows.length === 0) rows.push(el('p', '', 'Chưa có mẻ nào.'));
  $('history').replaceChildren(...rows);
}

// ==================== 9. VẼ LẠI TRANG ====================

function renderState() {
  $('online').textContent = online ? 'Trực tuyến' : 'Ngoại tuyến';
  $('online').className = online ? 'on' : '';
  if (!connected) $('state').textContent = 'Mất kết nối server';
  else if (!online) $('state').textContent = isMixing() ? 'Mất liên lạc với máy' : 'Máy ngoại tuyến';
  else if (!status) $('state').textContent = 'Chờ dữ liệu';
  else $('state').textContent = ERRORS[status.error] ?? STATES[status.state];
}

function render() {
  localStorage.setItem('gouache', JSON.stringify({ color, gram }));
  const mixing = isMixing();
  const problem = findProblem();

  renderState();
  renderPicker();
  renderRecipes();
  renderMachine();
  if (showJob) renderJob();
  $('choose').classList.toggle('off', showJob);
  $('job').classList.toggle('off', !showJob);
  $('progress').hidden = !showJob;
  $('history').inert = mixing && online;
  sizeButtons.forEach((button) => {
    button.classList.toggle('selected', Number(button.textContent) === gram);
  });

  const what = `${gram} g ${color.name ?? 'màu này'}`;
  $('go').textContent = mixing ? 'Dừng' : sending ? 'Đang gửi lệnh' : (showJob ? 'Pha lại ' : 'Pha ') + what;
  $('go').className = mixing ? 'running' : '';
  $('go').disabled = problem !== '' || sending;
  $('why').textContent = problem || message;
}

// ==================== 10. NHẬN DỮ LIỆU TỪ SERVER ====================

// Thấy mẻ mới bắt đầu thì chuyển sang hiện tiến độ, và chọn sẵn màu, cỡ của mẻ đó
// để "Pha lại" luôn đúng, kể cả khi mẻ được bấm từ nút trên máy.
let lastJob = null;
function followJob() {
  if (!isMixing()) return;
  showJob = true;
  sending = false;
  if (status.commandId === lastJob) return;
  lastJob = status.commandId;
  message = '';
  gram = Math.round(sum(status.target));
  $('gram').value = gram;
  selectColor(fullName(status.label), status.target.map((part) => (part / sum(status.target)) * 100));
}

function connect() {
  const socket = new WebSocket(location.origin.replace('http', 'ws') + '/ws');
  socket.onopen = () => {
    connected = true;
    render();
  };
  socket.onmessage = (event) => {
    const { type, data } = JSON.parse(event.data);
    if (type === 'result') loadHistory();
    if (type === 'status') online = data === 'online';
    if (type === 'telemetry') {
      if (status && sum(data.gram) > sum(status.gram) + 0.02) lastRise = Date.now();
      status = data;
      if (!isMixing()) message = '';
      if (status.state === 'IDLE') showJob = false; // máy vừa khởi động lại
      followJob();
      addPoint();
    }
    render();
  };
  // Mất kết nối thì 2 giây sau nối lại
  socket.onclose = () => {
    connected = false;
    online = false;
    render();
    setTimeout(connect, 2000);
  };
}

drawPalette();
render();
loadRecipes().then(loadHistory); // lịch sử cần tên màu trong danh sách đã lưu
connect();
