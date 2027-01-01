/**
 * Tipe umum yang dipakai lintas domain kontrak API Taxi Talaud.
 *
 * Catatan: banyak field dapat berupa string kosong atau tidak dikirim.
 * Semua field opsional ditandai dengan `?` agar pemakaian defensif.
 */

/** Bentuk amplop kesalahan standar dari API. */
export interface ApiError {
  code: string
  message: string
  details?: Record<string, unknown>
  request_id?: string
}

/** Titik koordinat geografis. */
export interface GeoPoint {
  lat: number
  lng: number
}

/** Respons berisi daftar sederhana. */
export interface ItemsResponse<T> {
  items: T[]
}

/** Pesan WebSocket dari server. */
export interface RealtimeMessage {
  type: string
  trip_id?: string
  data?: unknown
  at?: string
}
