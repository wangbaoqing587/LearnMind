import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { cpSync } from 'node:fs'
export default defineConfig({
  plugins: [
    vue(),
    {
      name: 'pdfjs-assets',
      writeBundle() {
        for (const folder of ['cmaps', 'standard_fonts', 'wasm'])
          cpSync('node_modules/pdfjs-dist/' + folder, '../web/bundle/assets/pdfjs/' + folder, {
            recursive: true,
          })
      },
    },
  ],
  server: { proxy: { '/api': 'http://127.0.0.1:8098' } },
  build: { outDir: '../web/bundle', emptyOutDir: true, target: 'es2022' },
})
