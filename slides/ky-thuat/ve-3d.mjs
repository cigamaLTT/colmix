// Vẽ các hình 3D trong slide từ đúng mô hình trên web (simulation/server/web/src/may-hinh.js).
// Chạy từ thư mục gốc: node slides/ky-thuat/ve-3d.mjs [tên hình...]   (cần npm ci trong web/ và chromium)
import { execFile } from 'node:child_process';
import { mkdtempSync, readFileSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { promisify } from 'node:util';

const here = dirname(fileURLToPath(import.meta.url));
const web = resolve(here, '../../simulation/server/web');
const out = resolve(here, 'anh');
const run = promisify(execFile);

// Mỗi hình: khung ảnh, chỗ đặt mắt, điểm nhìn, và trạng thái máy. Tọa độ mm như trong may-hinh.js.
const LEVEL = [82, 74, 66];
const STEP = { size: [900, 900], eye: [600, -640, 430], look: [143, -45, 84], fov: 27, level: LEVEL };
const PART = { size: [1100, 850], level: LEVEL };
const VIEWS = {
  '3d-may': { size: [1500, 1400], eye: [640, -760, 520], look: [146, -50, 90], fov: 23, level: LEVEL, gram: 220, mix: [0, 30, 70], hoses: [0, 1, 2] },
  '3d-do': { size: [1500, 1400], eye: [640, -760, 520], look: [146, -50, 90], fov: 23, level: LEVEL, gram: 220, mix: [0, 75, 25], hoses: [0, 1, 2] },
  '3d-cau-tao': { size: [1500, 1400], eye: [700, -640, 560], look: [152, -50, 94], fov: 25, level: LEVEL, gram: 220, mix: [60, 0, 40], hoses: [0, 1, 2] },
  '3d-ket-qua': { size: [1400, 1400], eye: [400, -900, 430], look: [134, -50, 90], fov: 21.5, level: LEVEL, gram: 220, mix: [85, 15, 0], hoses: [0, 1, 2] },
  '3d-buoc-1': { ...STEP, eye: [480, -480, 620], look: [142, -6, 90], fov: 30 },
  '3d-buoc-2': { ...STEP, eye: [420, -620, 330], look: [125, -127, 42], fov: 20.5, hide: 'box' },
  '3d-buoc-3': { ...STEP, gram: 60, mix: [100, 0, 0], pump: 0, hoses: [0] },
  '3d-buoc-4': { ...STEP, gram: 170, mix: [8, 92, 0], pump: 1, hoses: [1] },
  '3d-buoc-5': { ...STEP, gram: 250, mix: [6, 60, 34], pump: 2, hoses: [2] },
  '3d-buoc-6': { ...STEP, eye: [420, -560, 440], look: [125, -127, 42], fov: 20.5, gram: 250, mix: [6, 60, 34], stir: 0.9, hide: 'box' },
  '3d-cam-bien': { ...PART, eye: [430, -330, 520], look: [142, 95, 168], fov: 20 },
  '3d-bom': { ...PART, eye: [370, -330, 250], look: [116, 45, 54], fov: 24, hoses: [0, 1, 2], hide: 'front' },
  '3d-can': { ...PART, eye: [420, -760, 95], look: [125, -127, 48], fov: 17, liftTray: 45, hide: 'box' },
  '3d-khuay': { ...PART, eye: [360, -470, 420], look: [125, -127, 48], fov: 24, gram: 200, mix: [85, 15, 0], stir: 0.9, hide: 'box' },
};

const PAGE = `
import { createMachine } from './may.js';
import { mixColor } from ${JSON.stringify(join(web, 'src/mau.ts'))};

function draw(v) {
  const view = document.body.appendChild(document.createElement('div'));
  view.style.cssText = 'width:' + v.size[0] + 'px;height:' + v.size[1] + 'px';
  const m = createMachine(view, v.hoses ?? []);
  const { THREE, at, scene, camera, controls, renderer } = m;
  renderer.setAnimationLoop(null);
  renderer.setPixelRatio(1);
  renderer.setSize(...v.size);
  m.setXray(true);
  m.goal.level = v.level; m.shown.level = [...v.level];
  m.goal.gram = m.shown.gram = v.gram ?? 0;
  m.goal.pump = v.pump ?? -1; m.goal.flowing = v.pump !== undefined;
  if (v.mix) { m.goal.color = mixColor(v.mix); m.trayPaint.material.color.setRGB(...m.goal.color.map((c) => c / 255), THREE.SRGBColorSpace); }
  m.stirrer.rotation.y = v.stir ?? 0.25;
  // Bóng đổ nhẹ cho hình có khối
  renderer.shadowMap.enabled = true; renderer.shadowMap.type = THREE.PCFShadowMap;
  scene.traverse((part) => { if (part.isMesh && part.material.opacity > 0.5) part.castShadow = part.receiveShadow = true; });
  const c = m.sun.shadow.camera; c.left = c.bottom = -420; c.right = c.top = 420; c.far = 1600; m.sun.castShadow = true;
  m.sun.shadow.mapSize.set(2048, 2048); m.sun.shadow.bias = -0.0006; m.sun.shadow.normalBias = 1.5; m.sun.shadow.radius = 4;
  const floor = new THREE.Mesh(new THREE.PlaneGeometry(2400, 2400).rotateX(-Math.PI / 2), new THREE.ShadowMaterial({ opacity: 0.16 }));
  floor.position.y = -6.5; floor.receiveShadow = true; scene.add(floor);
  camera.fov = v.fov; camera.near = 40; camera.aspect = v.size[0] / v.size[1];
  controls.minDistance = 0; controls.maxPolarAngle = Math.PI;
  camera.position.copy(at(...v.eye)); controls.target.copy(at(...v.look)); camera.updateProjectionMatrix();
  m.frame();
  if (v.liftTray) { m.tray.position.y += v.liftTray; m.lid.visible = m.stirrer.visible = false; }
  // Chỉ giữ hộp hoặc chỉ giữ cụm cân, khay để nhìn rõ một bộ phận
  if (v.hide) for (const part of scene.children) {
    if (part.isLight || part === floor) continue;
    const { min, max } = new THREE.Box3().setFromObject(part);
    if (v.hide === 'front' ? 75 - min.z <= 1 : 75 - min.z > -20) part.visible = false;
  }
  renderer.render(scene, camera);
  const image = renderer.domElement.toDataURL('image/png');
  m.dispose(); renderer.forceContextLoss(); view.remove();
  return image;
}
const result = {};
try { for (const [name, view] of Object.entries(window.VIEWS)) result[name] = draw(view); }
catch (error) { result.error = String(error.stack); }
document.body.innerHTML = '<pre>' + JSON.stringify(result).replaceAll('<', '&lt;') + '</pre>';
`;

// Bản sao của mô hình, mở thêm các phần bên trong và tô màu cho ống đang có màu
function machineSource() {
  let code = readFileSync(join(web, 'src/may-hinh.js'), 'utf8');
  const swap = (from, to) => {
    if (code.split(from).length !== 2) throw new Error(`may-hinh.js đã đổi, không thấy đúng một chỗ: ${from}`);
    code = code.replace(from, () => to);
  };
  swap('createMachine(view) {', 'createMachine(view, hoses) {');
  swap("const clear = matte(0xffffff, { transparent: true, opacity: 0.3, depthWrite: false });",
    "const clear = hoses.includes(i) ? paint(COLORS[i]) : matte(0xffffff, { transparent: true, opacity: 0.55, depthWrite: false });");
  // Lọ và khay bằng nhựa trong, có màu nhẹ để thấy được thành
  const glass = "matte(0xffffff, { transparent: true, opacity: 0, depthWrite: false, side: THREE.DoubleSide })";
  if (code.split(glass).length !== 3) throw new Error('may-hinh.js đã đổi, không thấy lọ và khay');
  code = code.replaceAll(glass, "matte(0xa9c4d4, { transparent: true, opacity: 0.22, depthWrite: false, side: THREE.DoubleSide })");
  swap('renderer.setAnimationLoop(() => {', 'const frame = () => {');
  swap("    moved = false;\n  });", "    moved = false;\n  };\n  renderer.setAnimationLoop(frame);");
  swap('return { goal, setXray, dispose };', 'return { goal, setXray, dispose, frame, shown, THREE, at, scene, camera, controls, renderer, sun, lid, tray, stirrer, trayPaint };');
  return code;
}

const work = mkdtempSync(join(tmpdir(), 'colmix-3d-'));
try {
  writeFileSync(join(work, 'may.js'), machineSource());
  writeFileSync(join(work, 'trang.js'), PAGE);
  const { build } = await import(pathToFileURL(join(web, 'node_modules/vite/dist/node/index.js')).href);
  await build({
    root: work, configFile: false, logLevel: 'error',
    resolve: { alias: [{ find: /^three\/addons/, replacement: join(web, 'node_modules/three/examples/jsm') }, { find: /^three$/, replacement: join(web, 'node_modules/three/build/three.module.js') }] },
    build: { outDir: 'ra', lib: { entry: 'trang.js', formats: ['iife'], name: 'trang', fileName: () => 'trang.js' } },
  });
  const names = process.argv.length > 2 ? process.argv.slice(2) : Object.keys(VIEWS);
  // Chia ba phần chạy song song
  await Promise.all([0, 1, 2].map(async (part) => {
    const views = Object.fromEntries(names.filter((_, i) => i % 3 === part).map((name) => [name, VIEWS[name]]));
    const page = join(work, `${part}.html`);
    writeFileSync(page, `<!doctype html><meta charset="utf-8"><body><script>window.VIEWS=${JSON.stringify(views)}</script><script src="ra/trang.js"></script>`);
    const { stdout } = await run('chromium', ['--headless', '--no-sandbox', '--use-angle=swiftshader', '--enable-unsafe-swiftshader',
      `--user-data-dir=${join(work, 'chromium-' + part)}`, '--dump-dom', pathToFileURL(page).href], { timeout: 90000, maxBuffer: 1 << 28 });
    const { error, ...images } = JSON.parse(stdout.match(/<pre>(.*)<\/pre>/s)[1]);
    for (const [name, data] of Object.entries(images)) {
      writeFileSync(join(out, name + '.png'), Buffer.from(data.split(',')[1], 'base64'));
      console.log(name);
    }
    if (error) throw new Error(error);
  }));
} finally {
  rmSync(work, { recursive: true, force: true });
}
