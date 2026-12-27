// Vẽ đĩa chọn màu cho slide bằng đúng hàm của web (mau.ts). Chạy từ thư mục gốc: node slides/ky-thuat/ve-dia-mau.mjs   (cần ImageMagick)
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { colorAt, mixColor, toRatio } from '../../simulation/server/web/src/mau.ts';

const SIZE = 700;
const pixels = Buffer.alloc(SIZE * SIZE * 3);
for (let y = 0; y < SIZE; y++)
  for (let x = 0; x < SIZE; x++)
    pixels.set(mixColor(toRatio(colorAt((x / SIZE) * 2 - 1, (y / SIZE) * 2 - 1))).map(Math.round), (y * SIZE + x) * 3);
const ppm = Buffer.concat([Buffer.from(`P6 ${SIZE} ${SIZE} 255\n`), pixels]);
execFileSync('magick', ['ppm:-', '-quality', '93', fileURLToPath(new URL('anh/dia-mau.jpg', import.meta.url))], { input: ppm });
