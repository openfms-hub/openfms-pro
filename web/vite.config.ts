import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { productRuntimeVersionDefine } from './buildVersion'

export default defineConfig({
  plugins: [react()],
  define: productRuntimeVersionDefine(),
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
      '/_AMapService': 'http://localhost:8080',
    },
  },
})
