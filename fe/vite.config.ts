import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Khi dev (`npm run dev`), Vite chuyển /api sang backend local.
// Khi chạy production, việc này do Nginx / Ingress đảm nhận (phần DevOps).
export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    proxy: {
      '/api': { target: process.env.API_TARGET ?? 'http://localhost:5000', changeOrigin: true },
    },
  },
})
