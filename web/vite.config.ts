import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react()],
  // While developing, Vite shows the screens and passes /api on to the Go program.
  server: { proxy: { '/api': 'http://127.0.0.1:7410' } },
})
