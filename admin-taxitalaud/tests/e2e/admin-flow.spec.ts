import { expect, test, type Page } from '@playwright/test'

/**
 * Alur admin end-to-end (spec §7.2): login admin, verifikasi driver,
 * ubah tarif, lalu cek dokumentasi Scalar `/docs` dapat diakses.
 *
 * Prasyarat — disiapkan oleh CI (`api-go` + Postgres + Redis) atau `make e2e`:
 *   - API Go berjalan dan sudah dimigrasi + di-seed (akun admin + data tarif).
 *   - Panel admin Nuxt dijalankan otomatis oleh `playwright.config.ts`.
 *
 * Variabel lingkungan yang dibutuhkan:
 *   E2E_ADMIN_EMAIL     email akun admin (mis. dari `infra/seed/dev_seed.sql`)
 *   E2E_ADMIN_PASSWORD  kata sandi akun admin
 *   E2E_API_BASE        opsional, alamat API Go (default http://localhost:8080)
 */
const ADMIN_EMAIL = process.env.E2E_ADMIN_EMAIL ?? process.env.E2E_ADMIN_LOGIN
const ADMIN_PASSWORD = process.env.E2E_ADMIN_PASSWORD
const API_BASE = process.env.E2E_API_BASE ?? 'http://localhost:8080'

// Kredensial bersifat WAJIB: jangan lewati (skip) diam-diam agar kegagalan
// konfigurasi CI terlihat, bukan tersamar sebagai "semua lulus".
test.beforeAll(() => {
  if (!ADMIN_EMAIL || !ADMIN_PASSWORD) {
    throw new Error(
      'E2E_ADMIN_EMAIL dan E2E_ADMIN_PASSWORD wajib diisi untuk menjalankan alur admin.'
    )
  }
})

/**
 * Menunggu Nuxt selesai hidrasi.
 * Tanpa ini, isian yang diketik sebelum hidrasi akan dihapus kembali
 * oleh render pertama Vue sehingga tombol "Masuk" tetap nonaktif.
 */
async function waitHydrated(page: Page) {
  await page.waitForFunction(() => {
    const root = document.querySelector('#__nuxt')
    return Boolean(root && '__vue_app__' in root)
  })
}

/** Masuk ke panel admin lalu menunggu dashboard tampil. */
async function login(page: Page) {
  await page.goto('/login')
  await waitHydrated(page)
  await page.getByPlaceholder('admin@taxitalaud.test').fill(ADMIN_EMAIL!)
  await page.getByPlaceholder('••••••••').fill(ADMIN_PASSWORD!)
  await page.getByRole('button', { name: 'Masuk' }).click()
  await expect(page).toHaveURL(/\/$/)
}

/** Navigasi penuh ke sebuah rute lalu menunggu hidrasi Nuxt selesai. */
async function gotoHydrated(page: Page, path: string) {
  await page.goto(path)
  await waitHydrated(page)
}

test.describe('alur admin', () => {
  test('login admin lalu membuka dashboard', async ({ page }) => {
    await login(page)
    await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()
    await expect(page.getByText('Trip Hari Ini')).toBeVisible()
  })

  test('verifikasi driver: ubah status lalu tampil konfirmasi', async ({ page }) => {
    await login(page)
    await gotoHydrated(page, '/drivers')
    await expect(page.getByRole('heading', { name: 'Driver' })).toBeVisible()

    // Baris driver dari seed harus termuat sebelum aksi verifikasi dilakukan.
    const row = page.getByRole('row', { name: /Driver Taksi Contoh/ })
    await expect(row).toBeVisible()

    // Buka dialog verifikasi dengan catatan untuk driver tersebut.
    await row.getByRole('button', { name: 'Verifikasi dengan catatan' }).click()

    // Pilih dialog verifikasi secara spesifik (unik lewat deskripsinya).
    const dialog = page.getByRole('dialog')
      .filter({ hasText: 'Perubahan berlaku langsung pada akun driver terkait' })
    await expect(dialog).toBeVisible()
    await expect(dialog.getByText('Verifikasi Driver Taksi Contoh')).toBeVisible()

    // Kirim perubahan status (status baru = kebalikan status saat ini).
    await dialog.getByRole('button', { name: 'Simpan status' }).click()

    // Dialog tertutup dan toast konfirmasi muncul tanda API berhasil dipanggil.
    await expect(dialog).toBeHidden()
    await expect(page.getByText('Status driver diperbarui', { exact: true })).toBeVisible()
  })

  test('ubah tarif: simpan perubahan lalu tampil konfirmasi', async ({ page }) => {
    await login(page)
    await gotoHydrated(page, '/pricing')
    await expect(page.getByRole('heading', { name: 'Tarif' })).toBeVisible()

    // Kartu Taksi dirender lebih dulu (urutan TAXI sebelum OJEK).
    await expect(page.getByText('Taksi', { exact: true }).first()).toBeVisible()

    // Ubah tarif dasar pada kartu pertama menjadi nilai berbeda agar form "dirty".
    const baseFareInput = page.getByRole('spinbutton').first()
    const current = Number(await baseFareInput.inputValue())
    const next = Number.isFinite(current) ? current + 1000 : 13000
    await baseFareInput.fill(String(next))

    // Tombol simpan baru aktif setelah ada perubahan.
    const saveButton = page.getByRole('button', { name: 'Simpan Tarif', exact: true }).first()
    await expect(saveButton).toBeEnabled()
    await saveButton.click()

    // Dialog konfirmasi SweetAlert2 memakai teks "Simpan tarif".
    await page.getByRole('button', { name: 'Simpan tarif', exact: true }).click()

    // Toast sukses hanya muncul bila PUT /admin/pricing berhasil.
    await expect(page.getByText('Tarif tersimpan', { exact: true })).toBeVisible()
  })

  test('dokumentasi Scalar /docs dapat diakses', async ({ page }) => {
    const response = await page.request.get(`${API_BASE}/docs`)
    expect(response.ok()).toBeTruthy()

    // Halaman memuat referensi OpenAPI Scalar (spec §2: API Docs Scalar).
    const html = await response.text()
    expect(html).toContain('api-reference')
  })
})
