/**
 * Tipe driver API Taxi Talaud.
 */

import type { VehicleType, DriverStatus, DriverDocumentType } from './enums'
import type { GeoPoint } from './common'

/** Data driver. */
export interface Driver {
  user_id: string
  full_name: string
  phone: string
  license_number?: string
  vehicle_type: VehicleType
  vehicle_plate?: string
  vehicle_brand?: string
  vehicle_color?: string
  status: DriverStatus
  is_online: boolean
  rating?: number
  rating_count?: number
  total_trips?: number
  last_point?: GeoPoint
  last_location_at?: string | null
  created_at?: string
}

/** Dokumen verifikasi driver. */
export interface DriverDocument {
  id: string
  doc_type: DriverDocumentType
  file_url: string
  status: DriverStatus
  note?: string
  created_at?: string
}

/** Respons `GET /api/v1/admin/drivers/{id}`. */
export interface DriverDetail {
  driver: Driver
  documents: DriverDocument[]
}

/** Ringkasan daftar driver. */
export interface DriverSummary {
  total: number
  pending: number
  approved: number
  rejected: number
  online: number
}

/** Halaman daftar driver. */
export interface DriverPage {
  items: Driver[]
  total: number
  limit: number
  offset: number
  summary?: DriverSummary
}

/** Filter daftar driver. */
export interface DriverFilters {
  status?: string
  vehicle_type?: VehicleType
  q?: string
  online_only?: boolean
  limit?: number
  offset?: number
}

/** Payload verifikasi driver. */
export interface VerifyDriverInput {
  status: DriverStatus
  note?: string
}
