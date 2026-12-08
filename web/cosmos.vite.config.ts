import path from 'node:path'
import { defineConfig } from 'vite'
import viteReact from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// Dedicated config for the React Cosmos renderer: the app config loads the router plugin,
// which owns routing and conflicts with Cosmos's client-only renderer entry. The alias map
// mirrors vite.config.ts so fixtures resolve the same '@'-imports as production code.
export default defineConfig({
  // Isolated from the app dev server, which uses node_modules/.vite.
  cacheDir: 'node_modules/.vite-cosmos',
  plugins: [viteReact(), tailwindcss()],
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
