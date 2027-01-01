/**
 * Tipe autentikasi API Taxi Talaud.
 */

import type { Role, DriverStatus, UserStatus } from './enums'
import type { Driver } from './driver'

/** Pengguna ringkas pada sesi autentikasi. */
export interface AuthUser {
  id: string
  full_name: string
  roles: Role[]
  active_role: Role
}

/** Pasangan token dari server. */
export interface TokenPair {
  access_token: string
  refresh_token: string
  token_type: string
  expires_in: number
  expires_at: string
  refresh_expires_at: string
}

/** Sesi autentikasi lengkap. */
export interface AuthSession {
  user: AuthUser
  tokens: TokenPair
  driver_status?: DriverStatus
}

/** Permintaan login. */
export interface LoginRequest {
  login: string
  password: string
  role?: Role
}

/** Respons `GET /api/v1/auth/me`. */
export interface MeResponse {
  user: AuthUser
  email?: string
  phone?: string
  status?: UserStatus
  driver?: Driver
}
