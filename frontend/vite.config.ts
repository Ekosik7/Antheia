import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig(({ mode }) => {
  const { BACKEND_PROXY_TARGET } = loadEnv(mode, '.', 'BACKEND_PROXY_');
  const proxy = { '/api': BACKEND_PROXY_TARGET || 'http://127.0.0.1:8080' };

  return {
    plugins: [react()],
    server: { proxy },
    preview: { proxy },
  };
});
