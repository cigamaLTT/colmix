import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// npm run build tạo ra dist/, server Go nhúng thư mục đó vào file chạy.
// npm run dev để sửa giao diện: dữ liệu vẫn lấy từ server đang chạy ở cổng 8080.
export default defineConfig({
  plugins: [react()],
  build: { chunkSizeWarningLimit: 800, assetsInlineLimit: 0 },
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
      '/ws': { target: 'ws://localhost:8080', ws: true },
    },
  },
});
