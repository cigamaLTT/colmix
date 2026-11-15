// Tạo hình minh họa phần trộn màu cho slides và báo cáo, lấy số từ chính code của web.
// Chạy lại sau khi sửa pha-mau.js:  node tao-hinh-mau.js
const fs = require('fs'), path = require('path');
const code = fs.readFileSync(path.join(__dirname, '../simulation/server/web/pha-mau.js'), 'utf8');
const { PAINTS, REFLECTANCE: R, SCATTER: S, TO_RGB, K_OVER_S: KS, mixColor } =
  new Function(code + ';return { PAINTS, REFLECTANCE, SCATTER, TO_RGB, K_OVER_S, mixColor }')();

const mix = [0, 30, 70];
const part = mix.map((m, i) => m * S[i]), total = part[0] + part[1] + part[2];
let dat = 'nm t h v cam do luc lam\n';
for (let w = 0; w < 16; w++) {
  const ks = (part[0] * KS[0][w] + part[1] * KS[1][w] + part[2] * KS[2][w]) / total;
  const r = 1 + ks - Math.sqrt(ks * ks + 2 * ks);
  dat += [400 + 20 * w, R[0][w], R[1][w], R[2][w], r, ...TO_RGB.map((m) => m[w] * r)].map((x) => +x.toFixed(5)).join(' ') + '\n';
}

// Dải màu: 11 ô, từ 100% màu a đến 100% màu b
const rgb = (c) => '{rgb,255:red,' + Math.round(c[0]) + ';green,' + Math.round(c[1]) + ';blue,' + Math.round(c[2]) + '}';
const average = (m) => [0, 1, 2].map((k) => (m[0] * PAINTS[0][k] + m[1] * PAINTS[1][k] + m[2] * PAINTS[2][k]) / 100);
const strip = (a, b, how) => Array.from({ length: 11 }, (_, i) => {
  const m = [0, 0, 0]; m[a] = 100 - 10 * i; m[b] = 10 * i;
  return `\\fill[${'fill=' + rgb(how(m))}] (${i},0) rectangle ++(1.01,1);`;
}).join('\n');
const tex = '% Tạo bởi slides/tao-hinh-mau.js, đừng sửa tay\n' +
  Object.entries({ HV: [1, 2, mixColor], TV: [0, 2, mixColor], TH: [0, 1, mixColor], TVtb: [0, 2, average] })
    .map(([name, a]) => `\\newcommand{\\dai${name}}{${strip(...a)}}`).join('\n') + '\n';

for (const dir of ['.', '../bao-cao/hinh']) {
  fs.writeFileSync(path.join(__dirname, dir, 'tron-mau.dat'), dat);
  fs.writeFileSync(path.join(__dirname, dir, 'dai-mau.tex'), tex);
}
