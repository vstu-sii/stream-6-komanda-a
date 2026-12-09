import { fileURLToPath } from 'node:url'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  build: { license: { fileName: 'licenses.md' } },
  server: {
    host: '127.0.0.1',
    proxy: { '/api': process.env.SII_API_ORIGIN || 'http://127.0.0.1:8080' }
  },
  test: { include: ['tests/**/*.test.ts'] }
})
