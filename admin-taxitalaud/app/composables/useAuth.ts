/**
 * Komposabel autentikasi berbasis `useState` + `useCookie` (SSR-safe).
 * Tidak memakai Pinia untuk menghindari dependensi tambahan.
 */
import type {
  AuthSession,
  AuthUser,
  DriverStatus,
  LoginRequest,
  MeResponse,
  Role
} from '~/types/api'

/** Masa simpan cookie sesi (detik) — 30 hari. */
const COOKIE_MAX_AGE = 60 * 60 * 24 * 30

/** State sesi yang disimpan pada cookie (JSON). */
interface PersistedAuthState {
  user: AuthUser | null
  driver_status: DriverStatus | null
}

/** Opsi cookie bersama. */
function cookieOptions() {
  return {
    default: () => null,
    maxAge: COOKIE_MAX_AGE,
    sameSite: 'lax' as const,
    path: '/'
  }
}

/**
 * Komposabel sesi admin.
 * Menyediakan login, logout, refresh, fetchMe, dan pemeriksaan peran.
 */
export function useAuth() {
  const config = useRuntimeConfig()
  const baseURL = config.public.apiBase as string

  const accessToken = useCookie<string | null>('tt_access_token', cookieOptions())
  const refreshToken = useCookie<string | null>('tt_refresh_token', cookieOptions())
  const stateCookie = useCookie<string | null>('tt_auth_state', cookieOptions())

  /** State sesi yang sudah diparse dari cookie. */
  const session = computed<PersistedAuthState>(() => {
    if (!stateCookie.value) return { user: null, driver_status: null }
    try {
      const parsed = JSON.parse(stateCookie.value) as Partial<PersistedAuthState>
      return {
        user: parsed.user ?? null,
        driver_status: parsed.driver_status ?? null
      }
    } catch {
      return { user: null, driver_status: null }
    }
  })

  /** Pengguna aktif. */
  const user = computed<AuthUser | null>(() => session.value.user)
  /** Status driver (bila ada). */
  const driverStatus = computed<DriverStatus | null>(() => session.value.driver_status)
  /** Daftar peran pengguna. */
  const roles = computed<Role[]>(() => user.value?.roles ?? [])
  /** Peran aktif saat ini. */
  const activeRole = computed<Role | null>(() => user.value?.active_role ?? null)
  /** Apakah sesi dianggap aktif. */
  const isAuthenticated = computed(() => Boolean(accessToken.value) && Boolean(user.value))
  /** Apakah pengguna berperan ADMIN. */
  const isAdmin = computed(() => userHasRole(user.value, 'ADMIN'))

  /** Menyimpan sesi hasil login/refresh ke cookie. */
  function applySession(result: AuthSession) {
    accessToken.value = result.tokens?.access_token ?? null
    refreshToken.value = result.tokens?.refresh_token ?? null
    stateCookie.value = JSON.stringify({
      user: result.user ?? null,
      driver_status: result.driver_status ?? null
    } satisfies PersistedAuthState)
  }

  /** Menghapus seluruh cookie sesi. */
  function clear() {
    accessToken.value = null
    refreshToken.value = null
    stateCookie.value = null
  }

  /** Memeriksa peran tertentu. */
  function hasRole(role: Role): boolean {
    return userHasRole(user.value, role)
  }

  /** Header Authorization bila token tersedia. */
  function authHeaders(): Record<string, string> {
    return accessToken.value ? { Authorization: `Bearer ${accessToken.value}` } : {}
  }

  /** Login sebagai admin (meminta peran aktif ADMIN). */
  async function login(credentials: Omit<LoginRequest, 'role'>): Promise<AuthSession> {
    const result = await $fetch<AuthSession>('/api/v1/auth/login', {
      baseURL,
      method: 'POST',
      body: { ...credentials, role: 'ADMIN' } satisfies LoginRequest
    })
    applySession(result)
    return result
  }

  /** Menukar refresh token dengan sesi baru. Mengembalikan `true` bila berhasil. */
  async function refresh(): Promise<boolean> {
    if (!refreshToken.value) return false
    try {
      const result = await $fetch<AuthSession>('/api/v1/auth/refresh', {
        baseURL,
        method: 'POST',
        body: { refresh_token: refreshToken.value }
      })
      applySession(result)
      return true
    } catch {
      clear()
      return false
    }
  }

  /** Logout dan mencabut refresh token di server (best effort). */
  async function logout(): Promise<void> {
    const token = refreshToken.value
    clear()
    if (!token) return
    try {
      await $fetch('/api/v1/auth/logout', {
        baseURL,
        method: 'POST',
        body: { refresh_token: token }
      })
    } catch {
      // Abaikan kegagalan pencabutan; sesi lokal sudah dibersihkan.
    }
  }

  /** Mengambil profil terbaru akun yang sedang login. */
  async function fetchMe(): Promise<MeResponse | null> {
    if (!accessToken.value) return null
    const me = await $fetch<MeResponse>('/api/v1/auth/me', {
      baseURL,
      headers: authHeaders()
    })
    if (me?.user) {
      stateCookie.value = JSON.stringify({
        user: me.user,
        driver_status: me.driver?.status ?? session.value.driver_status
      } satisfies PersistedAuthState)
    }
    return me
  }

  return {
    // state
    user,
    roles,
    activeRole,
    driverStatus,
    isAuthenticated,
    isAdmin,
    accessToken,
    refreshToken,
    // aksi
    login,
    logout,
    refresh,
    fetchMe,
    hasRole,
    authHeaders,
    clear
  }
}
