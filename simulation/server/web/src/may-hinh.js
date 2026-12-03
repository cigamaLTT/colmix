// Dựng hình máy pha màu bằng Three.js. File này chỉ lo phần nhìn, không biết gì về server.
// createMachine(view) vẽ máy vào khung view, trả về các hàm để điều khiển hình.
// Đơn vị mm. Tọa độ: x trái sang phải, y trước ra sau, z dưới lên trên.
// Vị trí bơm, cảm biến, giá vòi, cân, khay lấy từ bản vẽ FreeCAD.
// Màn hình, nút và mạch chưa có trong bản vẽ nên đặt ở vị trí gợi ý.
import * as THREE from 'three';
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';

const T = 3; // độ dày bìa
const HIGH = 198;
const CELL = 68;
const LEFT = (250 - (3 * CELL + 4 * T)) / 2;
const DIVIDER = 150 - T - CELL;
const SLOT = [0, 1, 2].map((i) => LEFT + T + CELL / 2 + i * (CELL + T)); // tâm từng ngăn
const PUMP = [55, 125, 195];
const COLORS = [0x008bc6, 0xd41478, 0xffe114]; // C (xanh lơ), M (hồng), Y (vàng), giống PAINTS trong pha-mau.js
const BOTTLE = 140; // chiều cao màu khi chai đầy
const TRAY = [125, -127];
const TRAY_FLOOR = 24;
const PAINT_PER_GRAM = 0.1; // mm màu dâng lên trong khay cho mỗi gam, vẽ cao hơn thật cho dễ thấy

export function createMachine(view) {
  const at = (x, y, z) => new THREE.Vector3(x - 125, z, 75 - y);
  const scene = new THREE.Scene();

  const matte = (color, options = {}) => new THREE.MeshStandardMaterial({ color, roughness: 0.8, ...options });
  // Màu vẽ không chịu ánh sáng của cảnh, để lên hình đúng y mã màu
  const paint = (color) => new THREE.MeshBasicMaterial({ color, toneMapped: false });
  const KRAFT = matte(0xd3a673);
  const SHELL = matte(0xd3a673, { side: THREE.DoubleSide }); // các mặt làm trong suốt được
  const DARK = matte(0x22292f);
  const METAL = matte(0xb8c0c6, { metalness: 0.5, roughness: 0.4 });
  const EDGE = new THREE.LineBasicMaterial({ color: 0x17212b });

  function add(geometry, material, position, edges = true) {
    const mesh = new THREE.Mesh(geometry, material);
    mesh.position.copy(position);
    if (edges) mesh.add(new THREE.LineSegments(new THREE.EdgesGeometry(geometry, 30), EDGE));
    scene.add(mesh);
    return mesh;
  }
  // Khối hộp: góc nhỏ nhất và kích thước
  const box = ([x, y, z], [w, l, h], material) =>
    add(new THREE.BoxGeometry(w, h, l), material, at(x + w / 2, y + l / 2, z + h / 2));
  // Trụ đứng: tâm đáy, bán kính, chiều cao
  const tube = ([x, y, z], r, h, material, open = false) =>
    add(new THREE.CylinderGeometry(r, r, h, 48, 1, open), material, at(x, y, z + h / 2));
  // Khối màu có đáy cố định, đổi scale.y là đổi chiều cao
  function liquid([x, y, z], r, color) {
    const geometry = new THREE.CylinderGeometry(r, r, 1, 48).translate(0, 0.5, 0);
    return add(geometry, paint(color), at(x, y, z));
  }
  // Ống mềm hoặc dây đi qua các điểm
  function hose(points, r, material) {
    const curve = new THREE.CatmullRomCurve3(points.map((p) => at(...p)), false, 'catmullrom', 0.3);
    add(new THREE.TubeGeometry(curve, 80, r, 10), material, new THREE.Vector3(), false);
    return curve;
  }

  // ==================== VỎ BÌA ====================
  box([0, 0, -2 * T], [250, 150, 2 * T], KRAFT);
  box([0, 150 - T, 0], [250, T, HIGH], KRAFT);
  for (let i = 0; i < 4; i++) box([LEFT + i * (CELL + T), DIVIDER, 0], [T, CELL, HIGH], KRAFT);
  box([LEFT, DIVIDER - T, 0], [250 - 2 * LEFT, T, HIGH], SHELL);
  box([0, T, 0], [T, 150 - 2 * T, HIGH], KRAFT);
  box([250 - T, T, 0], [T, 150 - 2 * T, HIGH], SHELL);
  const front = new THREE.Shape([[0, 0], [250, 0], [250, HIGH], [0, HIGH]].map((p) => new THREE.Vector2(...p)));
  for (const x of PUMP) front.holes.push(new THREE.Path().absarc(x, 48, 3.5, 0, Math.PI * 2));
  add(new THREE.ExtrudeGeometry(front, { depth: T, bevelEnabled: false }), SHELL, at(0, T, 0));

  // ==================== CHAI, CẢM BIẾN, BƠM, ỐNG ====================
  const lines = SLOT.map((x, i) => {
    const y = DIVIDER + CELL / 2;
    tube([x, y, 0.5], 32.5, 150, matte(0xffffff, { transparent: true, opacity: 0, depthWrite: false, side: THREE.DoubleSide }), true);
    const bottle = liquid([x, y, 1], 31.5, COLORS[i]);

    // Giá cảm biến gác trên miệng ngăn, hai mắt HC-SR04 nhìn xuống
    box([x - 33, y - 18, HIGH], [66, 52, 3], KRAFT);
    box([x - 22.5, y - 6, HIGH + 3], [45, 20, 2], matte(0x1f6fb5));
    for (const side of [-13, 13]) tube([x + side, y + 4, HIGH - 9], 8, 9, METAL);

    // Bơm: đế bìa, động cơ ở dưới, đầu bơm ở trên có ba con lăn để thấy nó quay
    const px = PUMP[i];
    tube([px, 43, 0], 21, 3, KRAFT);
    tube([px, 43, 3], 14.5, 26, KRAFT);
    tube([px, 43, 29], 12.5, 9, METAL);
    tube([px, 43, 38], 15, 10, DARK);
    const rotor = new THREE.Group();
    rotor.position.copy(at(px, 43, 48));
    for (let k = 0; k < 3; k++) {
      const roller = new THREE.Mesh(new THREE.CylinderGeometry(4, 4, 7, 24), matte(0xf4f4f0));
      roller.position.set(8.5 * Math.cos((k * 2 * Math.PI) / 3), 3.5, 8.5 * Math.sin((k * 2 * Math.PI) / 3));
      rotor.add(roller);
    }
    scene.add(rotor);

    // Ống trong mờ, bên trong có các giọt màu chạy khi bơm đang chảy
    const clear = matte(0xffffff, { transparent: true, opacity: 0.3, depthWrite: false });
    const suck = hose([[x, y - 22, 8], [x, y - 24, 110], [x, y - 25, HIGH + 6], [x, y - 32, HIGH + 20], [x, 70, HIGH + 8], [px, 66, 120], [px, 58, 48]], 3.2, clear);
    const end = 125 + (px - 125) * 0.45;
    const push = hose([[px, 28, 47], [px, -8, 48], [px, -28, 56], [px, -32, 84], [px + (end - px) * 0.4, -46, 100], [end, -72, 92], [end, -78, 66]], 3.2, clear);
    const material = paint(COLORS[i]);
    const drops = [suck, push].flatMap((curve) =>
      Array.from({ length: 16 }, (_, k) => {
        const drop = new THREE.Mesh(new THREE.SphereGeometry(2.9, 12, 8), material);
        scene.add(drop);
        return { drop, curve, offset: k / 16 };
      }),
    );
    const stream = liquid([end, -78, TRAY_FLOOR], 2.4, COLORS[i]); // dòng màu rơi xuống khay
    return { bottle, rotor, drops, stream };
  });

  // Giá giữ ba vòi
  const rail = new THREE.Shape([[-80, 0], [80, 0], [80, 43], [-80, 43]].map((p) => new THREE.Vector2(...p)));
  for (const x of [-70, 0, 70]) rail.holes.push(new THREE.Path().absarc(x, 11, 4, 0, Math.PI * 2));
  add(new THREE.ExtrudeGeometry(rail, { depth: 4, bevelEnabled: false }), KRAFT, at(125, -43, 74)).rotation.x = -Math.PI / 2;

  // ==================== CÂN, KHAY, KHUẤY ====================
  const [tx, ty] = TRAY;
  tube([tx, ty, -6], 100, 5, KRAFT);
  box([tx - 68, ty - 6, -1], [24, 12.7, 3], KRAFT);
  box([tx - 68, ty - 6.35, 2], [80, 12.7, 12.7], METAL);
  box([tx - 12, ty - 6, 14.7], [24, 12.7, 3], KRAFT);
  tube([tx, ty, 17.7], 92, 6, KRAFT);
  const trayStart = scene.children.length;
  tube([tx, ty, 21.7], 90, 40, matte(0xffffff, { transparent: true, opacity: 0, depthWrite: false, side: THREE.DoubleSide }), true);
  const trayPaint = liquid([tx, ty, TRAY_FLOOR], 88.5, 0xffffff);
  const lidStart = scene.children.length;
  box([tx - 93, ty - 21, 61.7], [186, 32, 4], KRAFT);
  tube([tx, ty - 5, 65.7], 14, 11, METAL);
  tube([tx, ty - 5, 76.7], 12, 16, DARK);
  const stirrer = new THREE.Group();
  stirrer.position.copy(at(tx, ty - 5, 26));
  stirrer.add(new THREE.Mesh(new THREE.CylinderGeometry(2, 2, 36, 16).translate(0, 18, 0), METAL));
  stirrer.add(new THREE.Mesh(new THREE.BoxGeometry(90, 34, 3).translate(0, 17, 0), matte(0xf4f4f0)));
  scene.add(stirrer);
  // Gom thành hai cụm để nhấc ra được: thanh khuấy nằm trên miệng khay, và cái khay
  const lid = new THREE.Group();
  lid.add(...scene.children.slice(lidStart));
  const tray = new THREE.Group();
  tray.add(...scene.children.slice(trayStart));
  scene.add(lid, tray);

  // ==================== MÀN HÌNH, NÚT, MẠCH ====================
  box([22, -9, 122], [98, 9, 60], matte(0x1d7a4c));
  box([26, -12, 133], [90, 3, 38], DARK);
  const lcd = document.createElement('canvas');
  lcd.width = 640;
  lcd.height = 256;
  const lcdTexture = new THREE.CanvasTexture(lcd);
  lcdTexture.colorSpace = THREE.SRGBColorSpace;
  add(new THREE.PlaneGeometry(85, 34), new THREE.MeshBasicMaterial({ map: lcdTexture }), at(71, -12.4, 152), false);

  let written = '';
  function writeLcd(rows) {
    if (rows.join() === written) return;
    written = rows.join();
    moved = true;
    const pen = lcd.getContext('2d');
    pen.fillStyle = '#a9cf38';
    pen.fillRect(0, 0, 640, 256);
    pen.fillStyle = '#1c2a08';
    pen.font = 'bold 50px monospace';
    rows.forEach((row, i) => pen.fillText(row.slice(0, 20), 18, 52 + i * 60, 604));
    lcdTexture.needsUpdate = true;
  }

  // Ba nút như trên mạch: đổi màu, bắt đầu, dừng
  const buttons = ['next', 'start', 'stop'].map((name, i) => {
    const button = add(new THREE.CylinderGeometry(10, 10, 10, 32), matte([0x2456c4, 0x1f8f3f, 0xd12b2b][i]), at(150 + i * 32, -5, 152));
    button.rotation.x = Math.PI / 2;
    button.name = name;
    return button;
  });
  box([250, 60, 100], [5, 28, 56], DARK); // ESP32
  box([255, 65, 128], [3, 18, 24], METAL);
  box([250, 105, 128], [4, 20, 28], matte(0x1f8f4f)); // HX711
  box([250, 105, 96], [4, 18, 18], matte(0xa33a3a)); // hai mạch lái động cơ DRV8833
  box([250, 28, 96], [4, 18, 18], matte(0xa33a3a));
  SLOT.forEach((x, i) =>
    hose([[x + 10, 128, HIGH + 7], [Math.min(x + 60, 236), 138, HIGH + 12], [252, 120 - i * 6, HIGH + 4], [256, 88 - i * 4, 175], [256, 80 - i * 4, 157]], 1.1, DARK),
  );
  hose([[193, ty, 8], [235, ty + 10, 0], [262, -20, 4], [262, 60, 40], [256, 114, 95], [255, 115, 128]], 1.2, DARK);

  // ==================== KHUNG NHÌN ====================
  scene.add(new THREE.HemisphereLight(0xffffff, 0xb9a58c, 2.4));
  const sun = new THREE.DirectionalLight(0xffffff, 1.7);
  sun.position.set(250, 500, 380);
  scene.add(sun);

  const listening = new AbortController(); // đóng trang thì gỡ hết các listener một lượt
  const renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true });
  renderer.setPixelRatio(Math.min(devicePixelRatio, 2));
  view.prepend(renderer.domElement);
  const camera = new THREE.PerspectiveCamera(32, 1, 10, 4000);
  const controls = new OrbitControls(camera, renderer.domElement);
  controls.enablePan = false;
  controls.enableZoom = false; // để lăn chuột vẫn cuộn được trang, phóng to toàn màn hình mới bật
  renderer.domElement.style.touchAction = 'pan-y'; // trên điện thoại vuốt dọc vẫn cuộn trang
  document.addEventListener('fullscreenchange', () => (controls.enableZoom = document.fullscreenElement === view), { signal: listening.signal });
  controls.addEventListener('change', () => (moved = true));
  controls.maxPolarAngle = Math.PI * 0.52;
  controls.minDistance = 250;
  controls.maxDistance = 2200;
  controls.target.set(0, 78, 75);

  camera.position.set(330, 390, 690);
  let moved = true; // có gì thay đổi thì mới vẽ lại, đỡ tốn máy
  const resizing = new ResizeObserver(() => {
    const { clientWidth: w, clientHeight: h } = view;
    renderer.setSize(w, h);
    camera.aspect = w / h;
    camera.updateProjectionMatrix();
    moved = true;
    // Giữ hướng nhìn, chỉnh khoảng cách để cả máy vừa khung. Khung hẹp thì lùi ra xa.
    const distance = 740 * Math.max(1, 1.18 / camera.aspect);
    camera.position.sub(controls.target).setLength(distance).add(controls.target);
  });
  resizing.observe(view);

  function setXray(on) {
    SHELL.transparent = on;
    SHELL.opacity = on ? 0 : 1; // chỉ còn các cạnh, để màu bên trong không bị ám nâu
    SHELL.depthWrite = !on;
    SHELL.needsUpdate = true;
    moved = true;
  }

  // Bấm vào nút trên máy. Kéo chuột để xoay thì không tính là bấm.
  function onButton(handler) {
    const ray = new THREE.Raycaster();
    const hit = (event) => {
      const area = renderer.domElement.getBoundingClientRect();
      const point = new THREE.Vector2(((event.clientX - area.x) / area.width) * 2 - 1, 1 - ((event.clientY - area.y) / area.height) * 2);
      ray.setFromCamera(point, camera);
      return ray.intersectObjects(buttons, false)[0]?.object;
    };
    let down = [0, 0];
    renderer.domElement.addEventListener('pointerdown', (event) => (down = [event.clientX, event.clientY]));
    renderer.domElement.addEventListener('pointermove', (event) => (view.style.cursor = hit(event) ? 'pointer' : ''));
    renderer.domElement.addEventListener('click', (event) => {
      if (Math.hypot(event.clientX - down[0], event.clientY - down[1]) > 5) return;
      const button = hit(event);
      if (button) handler(button.name);
    });
  }

  // ==================== CHUYỂN ĐỘNG ====================
  // goal là trạng thái cần vẽ, do MayHinh.tsx đặt. Mức màu trong hình đuổi theo dần cho mượt.
  const goal = { level: [0, 0, 0], gram: 0, color: [255, 255, 255], pump: -1, flowing: false, stirring: false, trayAway: false };
  const shown = { level: [0, 0, 0], gram: 0, away: 0 };
  const paintColor = new THREE.Color();
  const clock = new THREE.Clock();
  let travel = 0;
  let wasMoving = false;

  renderer.setAnimationLoop(() => {
    const dt = Math.min(clock.getDelta(), 0.1);
    const near = (now, next) => {
      if (Math.abs(next - now) < 0.01) return next;
      moved = true;
      return now + (next - now) * Math.min(1, dt * 4);
    };
    if (goal.pump >= 0 || goal.stirring) moved = true;
    shown.gram = near(shown.gram, goal.gram);
    // Nhấc thanh khuấy lên trước, rồi rút khay ra phía người dùng
    shown.away = near(shown.away, goal.trayAway ? 1 : 0);
    lid.position.y = Math.min(1, shown.away * 2) * 75;
    tray.position.z = Math.max(0, shown.away * 2 - 1) * 120;
    const surface = shown.gram * PAINT_PER_GRAM;
    travel += dt * 0.5;

    lines.forEach(({ bottle, rotor, drops, stream }, i) => {
      shown.level[i] = near(shown.level[i], goal.level[i]);
      bottle.scale.y = Math.max(0.01, (shown.level[i] / 100) * BOTTLE);
      const running = goal.pump === i;
      const flowing = running && goal.flowing;
      if (running) rotor.rotation.y -= dt * 7;
      for (const { drop, curve, offset } of drops) {
        drop.visible = flowing;
        if (flowing) curve.getPointAt((offset + travel) % 1, drop.position);
      }
      stream.visible = flowing;
      stream.scale.y = 66 - TRAY_FLOOR;
    });

    trayPaint.visible = shown.gram > 0.3;
    trayPaint.scale.y = Math.max(0.3, surface);
    paintColor.setRGB(...goal.color.map((v) => v / 255), THREE.SRGBColorSpace);
    trayPaint.material.color.lerp(paintColor, Math.min(1, dt * 4));
    if (goal.stirring) stirrer.rotation.y += dt * 9;

    controls.update();
    if (moved || wasMoving) renderer.render(scene, camera); // vẽ thêm một lần sau khi mọi thứ dừng
    wasMoving = moved;
    moved = false;
  });

  function dispose() {
    renderer.setAnimationLoop(null);
    resizing.disconnect();
    listening.abort();
    controls.dispose();
    scene.traverse((part) => {
      part.geometry?.dispose();
      part.material?.dispose();
    });
    lcdTexture.dispose();
    renderer.dispose();
    renderer.domElement.remove();
  }

  return { goal, writeLcd, onButton, setXray, dispose };
}
