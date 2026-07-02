import { defineConfig } from 'vite'

export default defineConfig({
  server: {
    port: 5173,
  },
  // Serve ../data/ as static files so fetch('/h3index.json') works in dev
  publicDir: '../data',
})
