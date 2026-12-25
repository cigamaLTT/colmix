// Mô hình 3D máy pha màu đủ đồ. Đơn vị mm.
// Tọa độ viết trong file: x trái sang phải, y trước ra sau, z dưới lên trên (z = 0 là mặt trên của đáy).
// Vị trí bơm, cảm biến, giá vòi, cân, khay lấy từ bản vẽ FreeCAD. LCD, nút, mạch là vị trí gợi ý.
import * as THREE from 'three';
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js';

const T = 3; // độ dày bìa
const HIGH = 198;
const CELL = 68;
const LEFT = (250 - (3 * CELL + 4 * T)) / 2;
const DIVIDER = 150 - T - CELL;
const SLOT = [0, 1, 2].map((i) => LEFT + T + CELL / 2 + i * (CELL + T)); // tâm từng ngăn
const HOLE = [55, 125, 195];
const PAINT = [0x1ea5ce, 0xd6288c, 0xf2c214];
const TRAY = [125, -127]; // tâm khay

const at = (x, y, z) => new THREE.Vector3(x - 125, z, 75 - y);
const scene = new THREE.Scene();
scene.background = new THREE.Color(0xdcebf2);
const machine = new THREE.Group();
scene.add(machine);

const paint = (color, options = {}) => new THREE.MeshStandardMaterial({ color, roughness: 0.85, ...options });
const clear = (color, opacity) => paint(color, { transparent: true, opacity, depthWrite: false, side: THREE.DoubleSide });
const KRAFT = paint(0xd3a673);
const SHELL = paint(0xd3a673); // riêng cho các mặt sẽ làm trong suốt được
const DARK = paint(0x22292f);
const METAL = paint(0xb8c0c6, { metalness: 0.5, roughness: 0.4 });
const EDGE = new THREE.LineBasicMaterial({ color: 0x17212b });

function add(geometry, material, position, edges = true) {
  const mesh = new THREE.Mesh(geometry, material);
  mesh.position.copy(position);
  if (edges) mesh.add(new THREE.LineSegments(new THREE.EdgesGeometry(geometry, 30), EDGE));
  machine.add(mesh);
  return mesh;
}
// Khối hộp: góc nhỏ nhất và kích thước
const box = ([x, y, z], [w, l, h], material) =>
  add(new THREE.BoxGeometry(w, h, l), material, at(x + w / 2, y + l / 2, z + h / 2));
// Trụ đứng: tâm đáy, bán kính, chiều cao
const tube = ([x, y, z], r, h, material, open = false) =>
  add(new THREE.CylinderGeometry(r, r, h, 48, 1, open), material, at(x, y, z + h / 2));
// Ống mềm hoặc dây đi qua các điểm
function hose(points, r, material) {
  const curve = new THREE.CatmullRomCurve3(points.map((p) => at(...p)), false, 'catmullrom', 0.3);
  add(new THREE.TubeGeometry(curve, 80, r, 10), material, new THREE.Vector3(), false);
}

// ---------- Vỏ bìa ----------
box([0, 0, -2 * T], [250, 150, 2 * T], KRAFT);
box([0, 150 - T, 0], [250, T, HIGH], KRAFT);
for (let i = 0; i < 4; i++) box([LEFT + i * (CELL + T), DIVIDER, 0], [T, CELL, HIGH], KRAFT);
box([LEFT, DIVIDER - T, 0], [250 - 2 * LEFT, T, HIGH], SHELL);
box([0, T, 0], [T, 150 - 2 * T, HIGH], KRAFT);
box([250 - T, T, 0], [T, 150 - 2 * T, HIGH], SHELL);

// Mặt trước có ba lỗ
const front = new THREE.Shape([[0, 0], [250, 0], [250, HIGH], [0, HIGH]].map((p) => new THREE.Vector2(...p)));
for (const x of HOLE) front.holes.push(new THREE.Path().absarc(x, 48, 3.5, 0, Math.PI * 2));
add(new THREE.ExtrudeGeometry(front, { depth: T, bevelEnabled: false }), SHELL, at(0, T, 0));

// ---------- Ba ngăn: chai, cảm biến, bơm, ống ----------
SLOT.forEach((x, i) => {
  const y = DIVIDER + CELL / 2;
  tube([x, y, 0.5], 32.5, 150, clear(0xbfe6f5, 0.35), true);
  tube([x, y, 1], 31.5, 120, paint(PAINT[i], { transparent: true, opacity: 0.85 }));

  // Giá bìa gác trên miệng ngăn, mạch HC-SR04 nằm trên, hai mắt chui qua nhìn xuống
  const plate = new THREE.Shape([[-33, -36], [33, -36], [33, 36], [-33, 36]].map((p) => new THREE.Vector2(...p)));
  plate.holes.push(new THREE.Path([[-8, -33], [8, -33], [8, -19], [-8, -19]].map((p) => new THREE.Vector2(...p))));
  const g = add(new THREE.ExtrudeGeometry(plate, { depth: 3, bevelEnabled: false }), KRAFT, at(x, y, HIGH));
  g.rotation.x = -Math.PI / 2;
  box([x - 22.5, y - 6, HIGH + 3], [45, 20, 2], paint(0x1f6fb5));
  box([x - 5, y + 2, HIGH + 5], [10, 4, 4], METAL);
  for (const side of [-13, 13]) tube([x + side, y + 4, HIGH - 9], 8, 12, METAL);

  // Bơm: đế bìa tròn, vòng gá, động cơ ở dưới, đầu bơm ở trên
  const px = HOLE[i];
  tube([px, 43, 0], 21, 3, KRAFT);
  tube([px, 43, 3], 14.5, 26, KRAFT, false);
  tube([px, 43, 29], 12.5, 9, METAL);
  tube([px, 43, 38], 15, 14, DARK);

  const soft = paint(PAINT[i], { transparent: true, opacity: 0.8 });
  // Ống hút: từ đáy chai lên, qua lỗ trên giá cảm biến, vòng xuống bơm
  hose([[x, y - 12, 8], [x, y - 18, 110], [x, y - 25, HIGH + 6], [x, y - 32, HIGH + 20], [x, 70, HIGH + 8], [px, 66, 120], [px, 58, 48]], 2.5, soft);
  // Ống xả: qua lỗ mặt trước, lên giá vòi, rồi cong xuống khay
  const end = 125 + (px - 125) * 0.45;
  hose([[px, 28, 47], [px, -8, 48], [px, -28, 56], [px, -32, 84], [px + (end - px) * 0.4, -46, 100], [end, -72, 92], [end, -78, 60]], 2.5, soft);
});

// Giá giữ ba vòi, gắn lên mặt trước
const rail = new THREE.Shape([[-80, 0], [80, 0], [80, 43], [-80, 43]].map((p) => new THREE.Vector2(...p)));
for (const x of [-70, 0, 70]) rail.holes.push(new THREE.Path().absarc(x, 11, 3.5, 0, Math.PI * 2));
add(new THREE.ExtrudeGeometry(rail, { depth: 4, bevelEnabled: false }), KRAFT, at(125, -43, 74)).rotation.x = -Math.PI / 2;

// ---------- Cân, khay, khuấy ----------
const [tx, ty] = TRAY;
tube([tx, ty, -6], 100, 5, KRAFT);
box([tx - 68, ty - 6, -1], [24, 12.7, 3], KRAFT);
box([tx - 68, ty - 6.35, 2], [80, 12.7, 12.7], METAL);
box([tx - 12, ty - 6, 14.7], [24, 12.7, 3], KRAFT);
tube([tx, ty, 17.7], 92, 4, KRAFT);
tube([tx, ty, 21.7], 88, 2, KRAFT);
tube([tx, ty, 21.7], 90, 40, paint(0xe6c497, { side: THREE.DoubleSide }), true);
tube([tx, ty, 23.7], 87.5, 14, paint(0xe06a2a));
box([tx - 93, ty - 21, 61.7], [186, 32, 4], KRAFT);
tube([tx, ty - 5, 65.7], 14, 11, METAL);
tube([tx, ty - 5, 76.7], 12, 16, DARK);
tube([tx, ty - 5, 30], 2, 32, METAL);
box([tx - 30, ty - 6, 28], [60, 2, 11], paint(0xf4f4f0));

// ---------- LCD, nút, mạch (vị trí gợi ý) ----------
box([22, -9, 122], [98, 9, 60], paint(0x1d7a4c));
box([28, -12, 134], [86, 3, 34], paint(0xa9cf38));
[0x2456c4, 0x1f8f3f, 0xd12b2b].forEach((color, i) => {
  const button = add(new THREE.CylinderGeometry(9, 9, 10, 32), paint(color), at(150 + i * 32, -5, 152));
  button.rotation.x = Math.PI / 2;
});
box([250, 60, 100], [5, 28, 56], DARK); // ESP32
box([255, 65, 128], [3, 18, 24], METAL);
box([250, 105, 128], [4, 20, 28], paint(0x1f8f4f)); // HX711
box([250, 105, 96], [4, 18, 18], paint(0xa33a3a)); // hai mạch lái bơm DRV8833
box([250, 28, 96], [4, 18, 18], paint(0xa33a3a));
SLOT.forEach((x, i) => hose([[x + 10, 128, HIGH + 7], [Math.min(x + 60, 236), 138, HIGH + 12], [252, 120 - i * 6, HIGH + 4], [256, 88 - i * 4, 175], [256, 80 - i * 4, 157]], 1.1, DARK));
hose([[193, ty, 8], [235, ty + 10, 0], [262, -20, 4], [262, 60, 40], [256, 114, 95], [255, 115, 128]], 1.2, DARK);

// ==================== KHUNG NHÌN ====================
scene.add(new THREE.HemisphereLight(0xffffff, 0xb9a58c, 2.4));
const sun = new THREE.DirectionalLight(0xffffff, 1.7);
sun.position.set(250, 500, 380);
scene.add(sun);

const view = document.getElementById('view');
const renderer = new THREE.WebGLRenderer({ antialias: true, preserveDrawingBuffer: true });
renderer.setPixelRatio(Math.min(devicePixelRatio, 2));
view.prepend(renderer.domElement);
const camera = new THREE.PerspectiveCamera(32, 1, 10, 4000);
const controls = new OrbitControls(camera, renderer.domElement);
controls.enablePan = false;
controls.maxPolarAngle = Math.PI * 0.52;
const HOME = new THREE.Vector3(430, 440, 720);

function resize() {
  const { clientWidth: w, clientHeight: h } = view;
  renderer.setSize(w, h);
  camera.aspect = w / h;
  camera.updateProjectionMatrix();
  draw();
}
function goHome() {
  controls.target.set(0, 80, 75);
  const far = Math.max(1, 1.15 / camera.aspect); // màn hình dọc thì lùi ra xa hơn
  camera.position.copy(HOME).multiplyScalar(far);
  controls.minDistance = 250;
  controls.maxDistance = 2200;
  controls.update();
  draw();
}

// ---------- Số chỉ từng món ----------
const PINS = [
  { at: [196, 113, 95] },
  { at: [196, 120, 206] },
  { at: [195, 43, 45] },
  { at: [66, -40, 100] },
  { at: [205, -20, 80] },
  { at: [70, -160, 50] },
  { at: [180, -195, 8] },
  { at: [70, -14, 152] },
  { at: [258, 74, 125] },
];
const xray = document.getElementById('xray');
const pins = PINS.map((pin, i) => {
  const node = document.createElement('b');
  node.className = 'pin';
  node.textContent = i + 1;
  view.append(node);
  return { ...pin, node, point: at(...pin.at) };
});
// Số bị vật khác che thì ẩn đi. Vật trong suốt thì không tính là che.
const ray = new THREE.Raycaster();
function isBlocked(point) {
  const way = point.clone().sub(camera.position);
  ray.set(camera.position, way.clone().normalize());
  const hits = ray.intersectObjects(machine.children, false);
  return hits.some((hit) => !hit.object.material.transparent && hit.distance < way.length() - 20);
}
function draw() {
  renderer.render(scene, camera);
  for (const pin of pins) {
    const p = pin.point.clone().project(camera);
    pin.node.style.left = ((p.x + 1) / 2) * view.clientWidth + 'px';
    pin.node.style.top = ((1 - p.y) / 2) * view.clientHeight + 'px';
    pin.node.hidden = isBlocked(pin.point);
  }
}
xray.onchange = () => {
  SHELL.transparent = xray.checked;
  SHELL.opacity = xray.checked ? 0.16 : 1;
  SHELL.depthWrite = !xray.checked;
  SHELL.needsUpdate = true;
  draw();
};
document.getElementById('home').onclick = goHome;
controls.addEventListener('change', draw);
new ResizeObserver(resize).observe(view);
resize();
goHome();
