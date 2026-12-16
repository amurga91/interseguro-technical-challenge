import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// En desarrollo, las APIs se consumen a través de un proxy para evitar problemas de CORS.
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/svc/endorse': {
        target: 'http://localhost:3000',
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/svc\/endorse/, ''),
      },
      '/svc/routes': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/svc\/routes/, ''),
      },
    },
  },
});
