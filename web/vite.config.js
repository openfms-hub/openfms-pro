import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import fs from 'node:fs';
import path from 'node:path';

function readProductRuntimeVersion() {
    const versionPath = [
        path.resolve(process.cwd(), '..', 'VERSION'),
        path.resolve(process.cwd(), 'VERSION'),
    ].find(candidate => fs.existsSync(candidate));
    if (!versionPath)
        return 'dev';
    const version = fs.readFileSync(versionPath, 'utf8').trim();
    return version || 'dev';
}

export default defineConfig({
    plugins: [react()],
    define: {
        __OPENFMS_PRODUCT_RUNTIME_VERSION__: JSON.stringify(readProductRuntimeVersion()),
    },
    server: {
        port: 5173,
        proxy: {
            '/api': 'http://localhost:8080',
            '/ws': {
                target: 'ws://localhost:8080',
                ws: true,
            },
        },
    },
});
