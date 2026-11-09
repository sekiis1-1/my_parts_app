import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url' // ★ 追加

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      // ★ '@' が 'src' ディレクトリを指すように設定
      '@': fileURLToPath(new URL('./src', import.meta.url))
    },
  },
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