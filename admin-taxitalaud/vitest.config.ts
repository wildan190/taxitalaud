import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitest/config'

/**
 * Konfigurasi Vitest untuk unit test utilitas murni panel admin.
 * Playwright (E2E) dikonfigurasi terpisah di `playwright.config.ts`.
 */
export default defineConfig({
  resolve: {
    alias: {
      '~': fileURLToPath(new URL('./app', import.meta.url)),
      '~~': fileURLToPath(new URL('.', import.meta.url))
    }
  },
  test: {
    include: ['tests/unit/**/*.spec.ts'],
    environment: 'node',
    // --- Coverage gate -----------------------------------------------------
    // Ambang minimum dipakai CI agar cakupan tidak menurun (`pnpm test:coverage`).
    // Cakupan diukur pada `app/utils/**` (logika murni yang diuji Vitest di
    // environment node); halaman/komponen Vue diuji lewat Playwright E2E.
    // Nilai nyata saat ambang ditetapkan: stmt 70.4%, branch 73.1%,
    // func 92.6%, line 70.4% — ambang dibulatkan ke bawah agar stabil.
    coverage: {
      provider: 'v8',
      reporter: ['text', 'json-summary'],
      reportsDirectory: './coverage',
      include: ['app/utils/**/*.ts'],
      thresholds: {
        statements: 65,
        branches: 65,
        functions: 85,
        lines: 65
      }
    }
  }
})
