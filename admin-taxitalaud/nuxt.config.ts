// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  modules: [
    '@nuxt/eslint',
    '@nuxt/ui'
  ],

  devtools: {
    // Dapat dimatikan lewat env `NUXT_DEVTOOLS_ENABLED=false`, dipakai oleh
    // E2E Playwright agar promosi Nuxt DevTools tidak menutupi elemen UI.
    enabled: process.env.NUXT_DEVTOOLS_ENABLED !== 'false'
  },

  css: ['leaflet/dist/leaflet.css', '~/assets/css/main.css'],

  ui: {
    eslint: {
      rules: {
        'no-unknown-classes': 'error',
        'no-conflicting-classes': 'error',
        'no-palette-colors': 'error'
      }
    }
  },

  runtimeConfig: {
    public: {
      // Alamat API Go. Timpa lewat env `NUXT_PUBLIC_API_BASE` saat deploy.
      apiBase: 'http://localhost:8080',
      // Kredensial demo; hanya diisi otomatis pada halaman login saat mode dev.
      demoAdminLogin: '',
      demoAdminPassword: ''
    }
  },

  compatibilityDate: '2026-06-30',

  eslint: {
    config: {
      stylistic: {
        commaDangle: 'never',
        braceStyle: '1tbs'
      }
    }
  }
})
