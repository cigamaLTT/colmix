// Chọn màu trên đĩa: đổi qua lại giữa vị trí trên đĩa và tỉ lệ pha.
// Mảng 3 phần tử luôn theo thứ tự: C (xanh lơ), M (hồng), Y (vàng).
import '../pha-mau.js';

export type Three = [number, number, number];

const { PAINTS, mixColor } = (globalThis as unknown as { MAU: { PAINTS: Three[]; mixColor: (amounts: Three) => Three } }).MAU;
export { mixColor, PAINTS };

export const NAMES = ['Xanh lơ', 'Hồng', 'Vàng'];

export const sum = (list: readonly number[]) => list.reduce((a, b) => a + b, 0);
export const css = (rgb: readonly number[]) => `rgb(${rgb.map(Math.round).join(' ')})`;
export const oneDigit = (gram: number) => gram.toFixed(1).replace('.', ',');
export const map3 = (list: Three, change: (value: number, i: number) => number) => list.map(change) as Three;

// Bơm xong mà lệch không quá 2 g thì hiện tròn theo công thức, để khỏi phải bơm bù.
// Lượng nhỏ thì chỉ cho lệch 10%: cần 2 g mà ra 0,5 g là sai màu, không được hiện thành 2 g.
// Số cân thật vẫn nằm trong database, file CSV và hiện khi rê chuột vào.
const near = (gram: number, target: number) => (Math.abs(gram - target) <= Math.min(2, target * 0.1) ? target : gram);
const pumped = (state: string) => state === 'STIR' || state === 'DONE';
type Amounts = { state: string; gram: Three; target: Three };
export const shownTotal = ({ state, gram, target }: Amounts) => (pumped(state) ? near(sum(gram), sum(target)) : sum(gram));
export const shownGram = ({ state, gram, target }: Amounts) => (pumped(state) ? map3(gram, (value, i) => near(value, target[i])) : gram);

// Chữ đen hay trắng thì dễ đọc hơn trên nền này
export function textColor(rgb: Three) {
  const [r, g, b] = rgb.map((v) => (v / 255) ** 2.2);
  return 0.21 * r + 0.72 * g + 0.07 * b > 0.18 ? '#111' : '#fff';
}
export const paintStyle = (rgb: Three) => ({ background: css(rgb), color: textColor(rgb) });

// Một màu được chọn theo hai hướng của đĩa tròn:
//   hue   từ 0 đến 6, đi một vòng quanh đĩa qua 6 màu mốc dưới đây
//   vivid từ 0 (xám, giữa đĩa) đến 1 (rực nhất, mép đĩa, chỉ gồm hai màu gốc)
export type Spot = { hue: number; vivid: number };
export type Color = Spot & { name: string | null }; // màu chưa lưu thì name là null

export const HUES: { name: string; ratio: Three }[] = [
  { name: 'hồng', ratio: [0, 100, 0] },
  { name: 'cam', ratio: [0, 30, 70] },
  { name: 'vàng', ratio: [0, 0, 100] },
  { name: 'xanh lá', ratio: [65, 0, 35] },
  { name: 'xanh lơ', ratio: [100, 0, 0] },
  { name: 'tím', ratio: [60, 40, 0] },
];
const GREY: Three = [64, 24, 12]; // tỉ lệ trộn ra màu xám, tìm bằng mixColor

const blend = (a: Three, b: Three, share: number) => map3(a, (v, i) => v * (1 - share) + b[i] * share);

export function toRatio({ hue, vivid }: Spot): Three {
  const i = Math.floor(hue) % 6;
  const edge = blend(HUES[i].ratio, HUES[(i + 1) % 6].ratio, hue % 1);
  return blend(GREY, edge, vivid);
}

// Chiều ngược lại, dùng cho màu đã lưu và lịch sử: bớt hết phần xám đi thì còn lại hai màu gốc,
// rồi tìm xem tỉ lệ hai màu đó nằm giữa hai mốc nào.
export function fromRatio(ratio: Three): Spot {
  const grey = Math.min(...ratio.map((v, i) => v / GREY[i]));
  if (grey > 0.99) return { hue: 0, vivid: 0 };
  const edge = map3(ratio, (v, i) => Math.max(0, (v - GREY[i] * grey) / (1 - grey)));
  for (let i = 0; i < 6; i++) {
    const from = HUES[i].ratio;
    const to = HUES[(i + 1) % 6].ratio;
    const main = from.findIndex((v, k) => v !== to[k]);
    const share = (edge[main] - from[main]) / (to[main] - from[main]);
    const near = blend(from, to, share).every((v, k) => Math.abs(v - edge[k]) < 0.01);
    if (near && share > -0.001 && share < 1.001) return { hue: (i + Math.min(1, Math.max(0, share))) % 6, vivid: 1 - grey };
  }
  return { hue: 0, vivid: 0 };
}

// Tỉ lệ gửi cho máy: phần dưới 2% thì bỏ, còn lại làm tròn cho tổng đúng bằng 100.
// (So với 1.99 vì phép chia có thể cho ra 1.9999.)
// Ô màu trên trang cũng tô theo tỉ lệ này, nên thấy màu nào thì máy pha đúng màu đó.
export function recipeOf(color: Spot): Three {
  const parts = map3(toRatio(color), (part) => (part < 1.99 ? 0 : part));
  const total = sum(parts);
  const recipe = map3(parts, (part) => Math.round((part / total) * 100));
  recipe[recipe.indexOf(Math.max(...recipe))] += 100 - sum(recipe);
  return recipe;
}
export const rgbOf = (color: Spot) => mixColor(recipeOf(color));
export const sameColor = (a: Spot, b: Spot) => String(recipeOf(a)) === String(recipeOf(b));

// Đổi số gam từng màu ra phần trăm
export const percentOf = (gram: Three) => map3(gram, (part) => (part / sum(gram)) * 100);

// Chỉnh một bước: tông thì đi vòng quanh đĩa, độ rực thì dừng ở hai đầu
export function shift({ hue, vivid }: Spot, hueSteps: number, vividSteps: number): Color {
  return {
    hue: (hue + hueSteps * 0.15 + 6) % 6,
    vivid: Math.min(1, Math.max(0, vivid + vividSteps / 7)),
    name: null,
  };
}

// Đĩa màu: x, y từ -1 đến 1 tính từ tâm. Hồng ở trên cùng, đi theo chiều kim đồng hồ.
export function colorAt(x: number, y: number): Color {
  return { hue: ((Math.atan2(x, -y) / Math.PI) * 3 + 6) % 6, vivid: Math.min(1, Math.hypot(x, y)), name: null };
}

// Máy chỉ nhận tên màu không dấu, tối đa 16 chữ
export function removeAccents(text: string) {
  return text
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/đ/g, 'd')
    .replace(/Đ/g, 'D');
}
export const sameName = (a: string, b: string) => removeAccents(a).toLowerCase() === removeAccents(b).toLowerCase();
