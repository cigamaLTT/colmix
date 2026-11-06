// Tính màu khi trộn ba màu gouache CHINJOO: xanh trời (035), hồng cánh sen, vàng chanh.
// Mảng 3 phần tử trong cả dự án luôn theo thứ tự này: T (trời), H (hồng), V (vàng).
//
// Gouache là màu đục: ánh sáng vừa bị hút (K) vừa bị tán xạ (S). Lý thuyết Kubelka-Munk (1931)
// cho biết K/S của từng màu theo độ phản xạ R, rồi cộng được theo lượng màu:
//   K/S = (1 - R)² / 2R        R = 1 + K/S - √((K/S)² + 2·K/S)
// Phải tính riêng ở từng bước sóng thì trộn mới ra màu giống thật.
//
// Hãng không công bố số đo. Xanh trời lấy từ ảnh sản phẩm; hồng cánh sen và vàng chanh là
// giá trị ước lượng vì chưa có lọ. Có lọ thật thì đo lại PAINTS rồi tính lại REFLECTANCE.
const PAINTS = [
  [55, 116, 174],
  [205, 30, 98],
  [250, 222, 40],
];

// Độ phản xạ của từng màu ở 400, 420, ..., 700 nm: đường trơn nhất cho đúng màu ở trên (Burns 2017)
const REFLECTANCE = [
  [0.429, 0.4283, 0.4209, 0.395, 0.3474, 0.2889, 0.2292, 0.1758, 0.1347, 0.1071, 0.0908, 0.0825, 0.0792, 0.0781, 0.0779, 0.0778],
  [0.1962, 0.1928, 0.1636, 0.1017, 0.0552, 0.0333, 0.0252, 0.0268, 0.0426, 0.1054, 0.3367, 0.6381, 0.7545, 0.7871, 0.795, 0.7964],
  [0.0548, 0.0553, 0.0609, 0.0857, 0.1655, 0.3614, 0.6159, 0.7667, 0.8281, 0.8486, 0.8521, 0.8506, 0.8491, 0.8485, 0.8483, 0.8483],
];
// Độ tán xạ so với vàng chanh. Màu càng sáng thì tán xạ càng mạnh.
// Đây là giả định (lấy theo độ sáng), muốn chính xác phải pha thử rồi chỉnh.
const SCATTER = [0.225, 0.203, 1];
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
