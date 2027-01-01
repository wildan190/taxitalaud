import { expect, test } from '@playwright/test'

/**
 * Smoke test akses: halaman terproteksi dialihkan ke login
 * dan halaman login tampil lengkap tanpa backend.
 */
test.describe('akses panel admin', () => {
  test('mengalihkan rute terproteksi ke halaman login', async ({ page }) => {
    await page.goto('/')
    await expect(page).toHaveURL(/\/login$/)
  })

  test('mengalihkan halaman driver ke login tanpa sesi', async ({ page }) => {
    await page.goto('/drivers')
    await expect(page).toHaveURL(/\/login$/)
  })

  test('menampilkan formulir login', async ({ page }) => {
    await page.goto('/login')

    await expect(page.getByRole('heading', { name: 'Panel Admin Taxi Talaud' })).toBeVisible()
    await expect(page.getByPlaceholder('admin@taxitalaud.test')).toBeVisible()
    await expect(page.getByPlaceholder('••••••••')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Masuk' })).toBeVisible()
  })
})
