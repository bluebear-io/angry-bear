import path from 'node:path'
import { defineConfig } from 'vitest/config'
import viteReact from '@vitejs/plugin-react'

// Like cosmos.vite.config.ts, it omits the router plugin. The alias map mirrors vite.config.ts.
export default defineConfig({
  plugins: [viteReact()],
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
  test: {
    environment: 'jsdom',
    setupFiles: ['./vitest.polyfills.ts', './vitest.setup.ts'],
    include: ['src/**/*.{test,spec}.{ts,tsx}'],
  },
})
