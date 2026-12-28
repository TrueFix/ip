import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// The Go server embeds this build and serves it at /docs.
export default defineConfig({
  base: '/docs/',
  build: {
    outDir: '../internal/docsite/build',
    emptyOutDir: true,
    assetsInlineLimit: 0,
    // Keeps light-dark(), which these browsers and later ones understand.
    cssTarget: ['chrome123', 'firefox128', 'safari17.5'],
  },
  plugins: [react(), tailwindcss()],
})
