import { describe, expect, it } from 'vitest'
import { isAdminUser, resolveGuardRedirect, userHasRole } from '~/utils/auth-guard'
import type { AuthUser } from '~/types/api'

/** Membuat pengguna uji ringkas. */
function makeUser(roles: AuthUser['roles']): AuthUser {
  return { id: 'u1', full_name: 'Uji', roles, active_role: roles[0] ?? 'PASSENGER' }
}

describe('userHasRole', () => {
  it('mengenali peran yang dimiliki', () => {
    expect(userHasRole(makeUser(['PASSENGER', 'ADMIN']), 'ADMIN')).toBe(true)
    expect(userHasRole(makeUser(['DRIVER']), 'ADMIN')).toBe(false)
  })

  it('menangani nilai null/tanpa roles', () => {
    expect(userHasRole(null, 'ADMIN')).toBe(false)
    expect(userHasRole(undefined, 'ADMIN')).toBe(false)
  })
})

describe('isAdminUser', () => {
  it('benar hanya untuk pengguna dengan peran ADMIN', () => {
    expect(isAdminUser(makeUser(['ADMIN']))).toBe(true)
    expect(isAdminUser(makeUser(['DRIVER']))).toBe(false)
  })
})

describe('resolveGuardRedirect', () => {
  it('mengalihkan pengguna tanpa sesi ke /login', () => {
    expect(resolveGuardRedirect({ isAuthenticated: false, isAdmin: false })).toBe('/login')
  })

  it('mengalihkan pengguna login non-admin ke /login', () => {
    expect(resolveGuardRedirect({ isAuthenticated: true, isAdmin: false })).toBe('/login')
  })

  it('mengizinkan admin yang sudah login', () => {
    expect(resolveGuardRedirect({ isAuthenticated: true, isAdmin: true })).toBeNull()
  })

  it('pada halaman tamu, mengalihkan admin ke beranda', () => {
    expect(resolveGuardRedirect({ isAuthenticated: true, isAdmin: true, guestOnly: true })).toBe('/')
  })

  it('pada halaman tamu, membiarkan pengguna biasa tetap di halaman', () => {
    expect(resolveGuardRedirect({ isAuthenticated: false, isAdmin: false, guestOnly: true })).toBeNull()
  })
})
