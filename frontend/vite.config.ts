import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

function normalizedBasePath(value: string | undefined): string {
  if (!value || value === '/') return '/';
  return value.startsWith('/') ? (value.endsWith('/') ? value : `${value}/`) : `/${value}/`;
}

export default defineConfig({
  base: normalizedBasePath(process.env.VITE_BASE_PATH),
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
});
