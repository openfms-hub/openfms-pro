import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'
import { productRuntimeVersionDefine } from './buildVersion'

export default defineConfig({
  plugins: [react()],
  define: {
    ...productRuntimeVersionDefine(),
    __OPENFMS_PRODUCT_RUNTIME_VERSION__: JSON.stringify('v9.9-test'),
  },
  test: {
    globals: true,
    environment: 'jsdom',
    poolOptions: {
      threads: {
        singleThread: true,
      },
    },
    environmentOptions: {
      jsdom: {
        url: 'http://localhost/',
      },
    },
    setupFiles: './src/test/setup.ts',
    coverage: {
      provider: 'v8',
      reporter: ['text', 'html', 'lcov'],
      include: ['src/**/*.{ts,tsx}'],
      exclude: [
        'src/test/**',
        'src/main.tsx',
        'src/**/*.d.ts',
        'src/plugins/**',
        // 纯类型定义与 barrel 导出：无运行时逻辑，不应计入覆盖率
        'src/types/**',
        'src/**/*Types.ts',
        'src/map/types.ts',
        'src/components/**/index.ts',
      ],
      thresholds: {
        lines: 80,
        functions: 80,
        branches: 75,
        statements: 80,
      },
    },
    exclude: ['node_modules', 'dist', 'e2e'],
  },
})
