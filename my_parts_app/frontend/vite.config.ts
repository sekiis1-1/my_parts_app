import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      // /api で始まるリクエストを Go サーバー (http://localhost:8080) へ転送する
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})