import { writeFileSync } from 'node:fs'
import path from 'node:path'
import { defineConfig, type Plugin } from 'vite'
import viteReact from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { tanstackRouter } from '@tanstack/router-plugin/vite'

const OUT_DIR = 'dist'

// web/embed.go embeds dist/ and needs the directory to exist for `go build` without a web
// build, so the committed .gitkeep must survive Vite emptying the output directory.
const keepDistPlaceholder = (): Plugin => ({
  name: 'keep-dist-placeholder',
  apply: 'build',
  closeBundle: () => writeFileSync(path.resolve(__dirname, OUT_DIR, '.gitkeep'), ''),
})

export default defineConfig({
  plugins: [
    // The router plugin must come before React's.
    tanstackRouter({ target: 'react', autoCodeSplitting: true }),
    viteReact(),
    tailwindcss(),
    keepDistPlaceholder(),
  ],
  build: { outDir: OUT_DIR },
  server: { port: 3000 },
  resolve: {
    alias: {
      '@app': path.resolve(__dirname, 'src/app'),
      '@components': path.resolve(__dirname, 'src/components'),
      '@store': path.resolve(__dirname, 'src/store'),
      '@api': path.resolve(__dirname, 'src/api'),
      '@features': path.resolve(__dirname, 'src/features'),
      '@shared': path.resolve(__dirname, 'src/shared'),
      '@routes': path.resolve(__dirname, 'src/routes'),
      '@shadcn': path.resolve(__dirname, 'src/libs/shadcn'),
      '@test': path.resolve(__dirname, 'src/test'),
    },
  },
})
