// Tính màu khi trộn ba màu gốc C, M, Y (cyan, magenta, yellow): xanh lơ, hồng, vàng.
// Mảng 3 phần tử trong cả dự án luôn theo thứ tự C, M, Y.
//
// Gouache là màu đục: ánh sáng vừa bị hút (K) vừa bị tán xạ (S). Lý thuyết Kubelka-Munk (1931)
// cho biết K/S của từng màu theo độ phản xạ R, rồi cộng được theo lượng màu:
//   K/S = (1 - R)² / 2R        R = 1 + K/S - √((K/S)² + 2·K/S)
// Phải tính riêng ở từng bước sóng thì trộn mới ra màu giống thật.
//
// PAINTS là mã RGB của từng lọ. Đây là giá trị ước lượng, chưa đo trên lọ thật.
// Đo được thì sửa PAINTS, chạy  node simulation/tinh-phan-xa.js  rồi chép REFLECTANCE và SCATTER vào đây.
const PAINTS = [
  [0, 139, 198],
  [212, 20, 120],
  [255, 225, 20],
];

// Độ phản xạ của từng màu ở 400, 420, ..., 700 nm: đường trơn nhất cho đúng màu ở trên (Burns 2017)
const REFLECTANCE = [
  [0.5502, 0.5498, 0.5459, 0.5297, 0.4927, 0.4333, 0.3522, 0.2586, 0.1787, 0.1263, 0.0977, 0.0842, 0.079, 0.0773, 0.0768, 0.0768],
  [0.3148, 0.3086, 0.2547, 0.1421, 0.0668, 0.036, 0.0255, 0.0264, 0.0423, 0.1098, 0.3732, 0.6847, 0.7915, 0.8202, 0.8271, 0.8283],
  [0.0468, 0.0473, 0.0524, 0.075, 0.1517, 0.357, 0.6353, 0.7935, 0.8562, 0.8792, 0.8863, 0.8879, 0.888, 0.8879, 0.8879, 0.8879],
];
// Độ tán xạ so với vàng. Màu càng sáng thì tán xạ càng mạnh.
// Đây là giả định (lấy theo độ sáng), muốn chính xác phải pha thử rồi chỉnh.
const SCATTER = [0.3, 0.211, 1];
// Từ độ phản xạ đổi ra đỏ, lục, lam dưới ánh sáng ban ngày D65 (CIE 1931)
const TO_RGB = [
  [0.0025, 0.01997, 0.03894, 0.00214, -0.0651, -0.12965, -0.17613, -0.10119, 0.07727, 0.2848, 0.40807, 0.35316, 0.18868, 0.07155, 0.02037, 0.00464],
  [-0.00216, -0.01799, -0.03987, -0.01926, 0.04323, 0.13094, 0.24877, 0.29476, 0.24087, 0.13243, 0.0297, -0.01549, -0.01607, -0.00721, -0.00216, -0.0005],
  [0.01532, 0.13268, 0.34949, 0.37586, 0.18861, 0.04969, -0.00868, -0.03023, -0.03097, -0.02216, -0.01189, -0.00519, -0.0018, -0.00054, -0.00014, -3e-05],
];

const K_OVER_S = REFLECTANCE.map((paint) => paint.map((r) => (1 - r) ** 2 / (2 * r)));

// amounts: lượng ba màu, gam hay phần trăm đều được. Trả về [đỏ, lục, lam] từ 0 đến 255.
function mixColor(amounts) {
  const parts = amounts.map((amount, i) => amount * SCATTER[i]);
  const total = parts[0] + parts[1] + parts[2];
  const light = [0, 0, 0];
  for (let w = 0; w < K_OVER_S[0].length; w++) {
    const ks = (parts[0] * K_OVER_S[0][w] + parts[1] * K_OVER_S[1][w] + parts[2] * K_OVER_S[2][w]) / total;
    const r = 1 + ks - Math.sqrt(ks * ks + 2 * ks);
    for (let k = 0; k < 3; k++) light[k] += TO_RGB[k][w] * r;
  }
  return light.map((v) => 255 * (v <= 0.0031308 ? 12.92 * Math.max(0, v) : 1.055 * Math.min(1, v) ** (1 / 2.4) - 0.055));
}

// Cho giao diện (src/mau.ts) dùng. Không viết export, vì bao-cao/hinh/tao-hinh-mau.js và tinh-phan-xa.js đọc file này như script thường.
globalThis.MAU = { PAINTS, mixColor };
