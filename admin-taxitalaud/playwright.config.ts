import { defineConfig, devices } from '@playwright/test'

/** Basis URL panel admin saat pengujian E2E. */
const BASE_URL = process.env.E2E_BASE_URL ?? 'http://localhost:3000'

/**
 * Konfigurasi Playwright untuk pengujian E2E panel admin.
 * Ganti `E2E_BASE_URL` untuk menguji terhadap server yang sudah berjalan.
 */
export default defineConfig({
  testDir: './tests/e2e',
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 2 : 0,
  reporter: process.env.CI ? 'github' : 'list',
  use: {
    baseURL: BASE_URL,
    trace: 'on-first-retry'
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] } }
  ],
  // Server dev dijalankan otomatis kecuali E2E_BASE_URL disetel manual.
  webServer: process.env.E2E_BASE_URL
    ? undefined
    : {
        command: 'pnpm dev',
        url: BASE_URL,
        reuseExistingServer: !process.env.CI,
        timeout: 120_000,
        // Matikan Nuxt DevTools saat E2E agar promosinya tidak menutupi UI.
        env: { NUXT_DEVTOOLS_ENABLED: 'false' }
      }
})
