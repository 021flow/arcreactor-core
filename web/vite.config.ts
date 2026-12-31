import { readdirSync } from 'node:fs';
import path from 'node:path';
import process from 'node:process';
import VueI18nPlugin from '@intlify/unplugin-vue-i18n/vite';
import tailwindcss from '@tailwindcss/vite';
import vue from '@vitejs/plugin-vue';
import dotenv from 'dotenv';
import prismjs from 'vite-plugin-prismjs';
import svgLoader from 'vite-svg-loader';
import type { ViteUserConfig } from 'vitest/config';
import { defineConfig } from 'vitest/config';

dotenv.config({ path: path.resolve(import.meta.dirname, '../.env'), quiet: true });

const getEnvString = (envVar: string | undefined) => (envVar != null && envVar !== '' ? envVar : undefined);
const viteUserSessCookie = getEnvString(process.env.VITE_DEV_USER_SESS_COOKIE);
const viteDevProxy = getEnvString(process.env.VITE_DEV_PROXY);

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [
    vue(),
    VueI18nPlugin({
      include: path.resolve(import.meta.dirname, 'src/assets/locales/**'),
    }),
    (() => {
      const virtualModuleId = 'virtual:vue-i18n-supported-locales';
      const resolvedVirtualModuleId = `\0${virtualModuleId}`;

      const filenames = readdirSync('src/assets/locales/').map((filename) => filename.replace('.json', ''));

      return {
        name: 'vue-i18n-supported-locales',

        resolveId(id) {
          if (id === virtualModuleId) {
            return resolvedVirtualModuleId;
          }
        },

        load(id) {
          if (id === resolvedVirtualModuleId) {
            return `export const SUPPORTED_LOCALES = ${JSON.stringify(filenames)}`;
          }
        },
      };
    })(),
    svgLoader(),
    prismjs({
      languages: ['yaml'],
    }),
    tailwindcss(),
  ],
  resolve: {
    alias: {
      '~/': `${path.resolve(import.meta.dirname, 'src')}/`,
    },
  },
  logLevel: 'warn',
  server: {
    allowedHosts: true,
    host: process.env.VITE_DEV_SERVER_HOST ?? '127.0.0.1',
    port: 8010,
    proxy:
      viteDevProxy !== undefined
        ? {
            '/api': {
              target: viteDevProxy,
              changeOrigin: true,
              headers: {
                cookie: viteUserSessCookie !== undefined ? `user_sess=${viteUserSessCookie}` : '',
              },
            },
            '/web-config.js': {
              target: viteDevProxy,
              changeOrigin: true,
              headers: {
                cookie: viteUserSessCookie !== undefined ? `user_sess=${viteUserSessCookie}` : '',
              },
            },
            '/authorize': {
              target: viteDevProxy,
              changeOrigin: true,
            },
          }
        : undefined,
  },
  test: {
    globals: true,
    environment: 'jsdom',
  },
} as ViteUserConfig);
