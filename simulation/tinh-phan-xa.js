// Tính REFLECTANCE và SCATTER cho pha-mau.js từ mã RGB của ba lọ màu.
// Có lọ thật: đo lại mã RGB, sửa PAINTS trong pha-mau.js, chạy  node simulation/tinh-phan-xa.js
// rồi chép kết quả vào pha-mau.js. Đo được bằng máy quang phổ thì điền thẳng, khỏi cần file này.
//
// Cách làm (Burns, 2017): trong mọi đường phản xạ cho ra đúng mã RGB, chọn đường trơn nhất.
// Đặt R = (tanh z + 1) / 2 để R luôn nằm giữa 0 và 1, rồi tìm z có tổng bình phương độ dốc nhỏ nhất.
const fs = require('fs');
const code = fs.readFileSync(__dirname + '/server/web/pha-mau.js', 'utf8');
const { PAINTS, TO_RGB } = new Function(code + ';return { PAINTS, TO_RGB }')();
const N = TO_RGB[0].length;

const toLinear = (v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4);

// Giải hệ phương trình tuyến tính bằng khử Gauss
function solve(A, b) {
  const M = A.map((row, i) => [...row, b[i]]);
  for (let i = 0; i < M.length; i++) {
    const best = M.reduce((p, row, r) => (r >= i && Math.abs(row[i]) > Math.abs(M[p][i]) ? r : p), i);
    [M[i], M[best]] = [M[best], M[i]];
    for (let r = 0; r < M.length; r++) {
      if (r === i) continue;
      const f = M[r][i] / M[i][i];
      for (let c = i; c <= M.length; c++) M[r][c] -= f * M[i][c];
    }
  }
  return M.map((row, i) => row[M.length] / row[i]);
}

function reflectance(rgb) {
  const goal = rgb.map(toLinear);
  const z = Array(N).fill(0);
  const lambda = [0, 0, 0];
  for (let round = 0; round < 200; round++) {
    const d1 = z.map((v) => (1 - Math.tanh(v) ** 2) / 2);
    const d2 = z.map((v, i) => -2 * Math.tanh(v) * d1[i]);
    const A = Array.from({ length: N + 3 }, () => Array(N + 3).fill(0));
    const F = Array(N + 3).fill(0);
    for (let i = 0; i < N; i++) {
      for (const j of [i - 1, i + 1]) {
        if (j < 0 || j >= N) continue;
        A[i][i] += 2;
        A[i][j] -= 2;
        F[i] += 2 * (z[i] - z[j]);
      }
      const pull = TO_RGB.reduce((s, row, k) => s + row[i] * lambda[k], 0);
      A[i][i] += d2[i] * pull;
      F[i] += d1[i] * pull;
      TO_RGB.forEach((row, k) => (A[i][N + k] = A[N + k][i] = row[i] * d1[i]));
    }
    TO_RGB.forEach((row, k) => (F[N + k] = row.reduce((s, t, i) => s + (t * (Math.tanh(z[i]) + 1)) / 2, 0) - goal[k]));
    const step = solve(A, F.map((v) => -v));
    const size = Math.min(1, 2 / Math.max(...step.slice(0, N).map(Math.abs)));
    z.forEach((_, i) => (z[i] += size * step[i]));
    lambda.forEach((_, k) => (lambda[k] += size * step[N + k]));
    if (Math.max(...step.map(Math.abs)) < 1e-9) return z.map((v) => (Math.tanh(v) + 1) / 2);
  }
  throw new Error('không tìm được đường phản xạ cho ' + rgb);
}

// Độ tán xạ: giả định tỉ lệ với độ sáng của màu, lấy vàng làm mốc
const brightness = (rgb) => rgb.map(toLinear).reduce((s, v, k) => s + v * [0.2126, 0.7152, 0.0722][k], 0);

module.exports = { reflectance, brightness };
if (require.main === module) {
  const round = (v, n) => Number(v.toFixed(n));
  console.log('const REFLECTANCE = [');
  for (const rgb of PAINTS) console.log(`  [${reflectance(rgb).map((r) => round(r, 4)).join(', ')}],`);
  console.log('];');
  console.log(`const SCATTER = [${PAINTS.map((p) => round(brightness(p) / brightness(PAINTS[2]), 3)).join(', ')}];`);
}
