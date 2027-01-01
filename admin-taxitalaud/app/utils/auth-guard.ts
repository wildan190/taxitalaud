/**
 * Logika penjaga (guard) autentikasi yang murni dan dapat diuji unit.
 * Dipisah dari komposabel agar tidak bergantung pada konteks Nuxt.
 */
import type { AuthUser, Role } from '../types/api'

/** Memeriksa apakah pengguna memiliki peran tertentu. */
export function userHasRole(user: AuthUser | null | undefined, role: Role): boolean {
  return Array.isArray(user?.roles) && user.roles.includes(role)
}

/** Memeriksa apakah pengguna berperan ADMIN. */
export function isAdminUser(user: AuthUser | null | undefined): boolean {
  return userHasRole(user, 'ADMIN')
}

/** Masukan untuk perhitungan pengalihan rute. */
export interface GuardInput {
  /** Apakah sesi dianggap aktif (token + user tersedia). */
  isAuthenticated: boolean
  /** Apakah pengguna berperan ADMIN. */
  isAdmin: boolean
  /** Penjaga khusus halaman tamu (mis. `/login`). */
  guestOnly?: boolean
}

/**
 * Menentukan tujuan pengalihan rute.
 * Mengembalikan `null` bila rute boleh diakses apa adanya.
 */
export function resolveGuardRedirect(input: GuardInput): string | null {
  if (input.guestOnly) {
    // Halaman tamu: hanya pengguna admin yang sudah login yang dialihkan.
    return input.isAdmin ? '/' : null
  }

  if (!input.isAuthenticated || !input.isAdmin) {
    return '/login'
  }

  return null
}
