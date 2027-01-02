/**
 * Tipe admin API Taxi Talaud: pengguna, tarif, pembayaran, audit,
 * pengumuman, geofence, dan titik penting (POI).
 */

import type {
  Role,
  UserStatus,
  VehicleType,
  MidtransMode,
  PaymentMethod,
  AnnouncementAudience,
  AnnouncementSeverity,
  PoiCategory,
  DiscountType
} from './enums'
import type { Driver } from './driver'

/** Payload pembuatan pengguna oleh admin. */
export interface CreateUserInput {
  email?: string
  phone?: string
  full_name: string
  password: string
  roles: Role[]
  driver?: {
    license_number?: string
    vehicle_type?: VehicleType
    vehicle_plate?: string
    vehicle_brand?: string
    vehicle_color?: string
  }
}

/** Pengguna hasil pembuatan oleh admin. */
export interface AdminUser {
  id: string
  email?: string
  phone?: string
  full_name: string
  roles: Role[]
  status: UserStatus
  driver?: Driver
  created_at?: string
}

/** Konfigurasi tarif per jenis layanan. */
export interface Pricing {
  id: string
  vehicle_type: VehicleType
  base_fare: number
  per_km: number
  per_minute: number
  minimum_fare: number
  surge_multiplier: number
  cancel_fee: number
  active: boolean
  updated_at?: string
}

/** Payload `PUT /api/v1/admin/pricing`. */
export interface PricingInput {
  vehicle_type: VehicleType
  base_fare: number
  per_km: number
  per_minute?: number
  minimum_fare: number
  surge_multiplier?: number
  cancel_fee?: number
  active?: boolean
}

/** Konfigurasi pembayaran yang diatur admin. */
export interface PaymentSettings {
  cash_active: boolean
  midtrans_active: boolean
  wallet_active: boolean
  midtrans_server_key: string
  midtrans_client_key: string
  midtrans_merchant_id: string
  midtrans_mode: MidtransMode
  /** Metode yang sedang aktif menurut server. */
  methods?: PaymentMethod[]
  updated_at?: string
}

/** Payload `PUT /api/v1/admin/payment`. */
export interface PaymentSettingsInput {
  cash_active: boolean
  midtrans_active: boolean
  wallet_active: boolean
  midtrans_server_key?: string
  midtrans_client_key?: string
  midtrans_merchant_id?: string
  midtrans_mode: MidtransMode
}

/** Catatan audit. */
export interface AuditEntry {
  id: number
  actor_id?: string
  actor_role?: string
  action: string
  entity: string
  entity_id?: string
  before?: Record<string, unknown> | null
  after?: Record<string, unknown> | null
  ip?: string
  created_at?: string
}

/** Respons audit log. */
export interface AuditResponse {
  items: AuditEntry[]
  total: number
}

/** Pengumuman operasional. */
export interface Announcement {
  id: string
  title: string
  body: string
  audience: AnnouncementAudience
  severity: AnnouncementSeverity
  active: boolean
  published_at?: string
}

/** Payload pembuatan pengumuman. */
export interface AnnouncementInput {
  title: string
  body: string
  audience?: AnnouncementAudience
  severity?: AnnouncementSeverity
}

/** Kotak pembatas geofence. */
export interface GeofenceBbox {
  min_lat: number
  min_lng: number
  max_lat: number
  max_lng: number
}

/** Konfigurasi geofence Talaud. */
export interface Geofence {
  name?: string
  bbox?: GeofenceBbox
  polygons?: number[][][]
  updated_at?: string
}

/** Payload `PUT /api/v1/admin/geofence`. */
export interface GeofenceInput {
  polygons: number[][][]
  bbox?: GeofenceBbox
}

/** Titik penting (POI) di Kepulauan Talaud. */
export interface Poi {
  id: string
  name: string
  category: PoiCategory
  island: string
  address?: string
  lat: number
  lng: number
}

/** Payload pembuatan/perubahan POI (tanpa `id`). */
export interface PoiInput {
  name: string
  category: PoiCategory
  island: string
  address?: string
  lat: number
  lng: number
}

/** Respons daftar POI admin yang terpaginasi. */
export interface PoiPage {
  items: Poi[]
  total: number
  limit: number
  offset: number
}

/** Parameter paginasi daftar POI admin. */
export interface PoiFilters {
  limit?: number
  offset?: number
}

/** Voucher diskon yang dibuat admin dan dipakai penumpang. */
export interface Voucher {
  id: string
  code: string
  description: string
  discount_type: DiscountType
  discount_value: number
  /** Batas potongan untuk diskon persen (0 = tanpa batas). */
  max_discount: number
  /** Tarif minimum agar voucher dapat dipakai (0 = tanpa syarat). */
  min_fare: number
  /** Kuota pemakaian (0 = tanpa batas). */
  quota: number
  used_count: number
  starts_at?: string | null
  ends_at?: string | null
  active: boolean
  created_at?: string
  updated_at?: string
}

/** Payload pembuatan/perubahan voucher (tanpa `id`). */
export interface VoucherInput {
  code: string
  description?: string
  discount_type: DiscountType
  discount_value: number
  max_discount?: number
  min_fare?: number
  quota?: number
  starts_at?: string | null
  ends_at?: string | null
  active?: boolean
}

/** Respons daftar voucher admin yang terpaginasi. */
export interface VoucherPage {
  items: Voucher[]
  total: number
  limit: number
  offset: number
}

/** Parameter paginasi daftar voucher admin. */
export interface VoucherFilters {
  limit?: number
  offset?: number
}

/** Status transaksi top-up saldo dompet. */
export type TopUpStatus = 'PENDING' | 'PAID' | 'FAILED'

/** Transaksi top-up saldo dompet penumpang. */
export interface TopUp {
  id: string
  user_id: string
  /** Nama penumpang yang melakukan top-up. */
  user_name: string
  /** ID pesanan Midtrans, mis. `TOPUP-xxxxxxxx-1700000000`. */
  order_id: string
  gross_amount_idr: number
  status: TopUpStatus
  /** Jenis pembayaran Midtrans, mis. `gopay`. */
  payment_type: string
  paid_at?: string | null
  created_at?: string
}

/** Respons daftar top-up admin yang terpaginasi. */
export interface TopUpPage {
  items: TopUp[]
  total: number
  limit: number
  offset: number
}

/** Parameter paginasi daftar top-up admin. */
export interface TopUpFilters {
  limit?: number
  offset?: number
}
