/**
 * Tipe bersama yang mereplikasi kontrak API Taxi Talaud
 * (lihat `api-go/docs/openapi.yaml`, bagian `components.schemas`).
 *
 * Catatan: banyak field dapat berupa string kosong atau tidak dikirim.
 * Semua field opsional ditandai dengan `?` agar pemakaian defensif.
 */

// --- Enum dasar --------------------------------------------------------------

/** Peran akun yang dikenali sistem. */
export type Role = 'PASSENGER' | 'DRIVER' | 'ADMIN'

/** Status akun pengguna. */
export type UserStatus = 'ACTIVE' | 'SUSPENDED' | 'BLOCKED'

/** Status verifikasi driver. */
export type DriverStatus = 'PENDING' | 'APPROVED' | 'REJECTED' | 'SUSPENDED'

/** Jenis layanan. Nilai enum tepat: `TAXI` dan `OJEK`. */
export type VehicleType = 'TAXI' | 'OJEK'

/** Status siklus hidup trip. */
export type TripStatus
  = | 'REQUESTED'
    | 'DRIVER_ASSIGNED'
    | 'DRIVER_ARRIVING'
    | 'IN_PROGRESS'
    | 'COMPLETED'
    | 'CANCELLED'

/** Sasaran penerima pengumuman. */
export type AnnouncementAudience = 'ALL' | 'PASSENGER' | 'DRIVER'

/** Tingkat kepentingan pengumuman. */
export type AnnouncementSeverity = 'INFO' | 'WARNING' | 'CRITICAL'

/** Jenis dokumen verifikasi driver. */
export type DriverDocumentType
  = | 'SIM'
    | 'STNK'
    | 'KTP'
    | 'SKCK'
    | 'FOTO_KENDARAAN'
    | 'SELFIE'

/** Metode pembayaran yang dapat dipilih penumpang. */
export type PaymentMethod = 'CASH' | 'MIDTRANS'

/** Lingkungan Midtrans yang dipakai. */
export type MidtransMode = 'SANDBOX' | 'PRODUCTION'

/** Kategori titik penting (POI). Sesuai seed `0003_seed_pois_talaud.up.sql`. */
export type PoiCategory
  = | 'PORT'
    | 'AIRPORT'
    | 'MARKET'
    | 'HOSPITAL'
    | 'SCHOOL'
    | 'GOVERNMENT'
    | 'HOTEL'
    | 'TOURISM'
    | 'TERMINAL'

// --- Kesalahan standar -------------------------------------------------------

/** Bentuk amplop kesalahan standar dari API. */
export interface ApiError {
  code: string
  message: string
  details?: Record<string, unknown>
  request_id?: string
}

// --- Kesehatan layanan -------------------------------------------------------

/** Respons `GET /healthz`. */
export interface HealthResponse {
  status?: string
  app?: string
  version?: string
  env?: string
  time?: string
}

/** Respons `GET /readyz`. */
export interface ReadyResponse {
  status?: 'ready' | 'degraded'
  checks?: {
    postgres?: 'ok' | 'error'
    redis?: 'ok' | 'error'
  }
  websocket_connections?: number
  time?: string
}

// --- Autentikasi -------------------------------------------------------------

/** Titik koordinat geografis. */
export interface GeoPoint {
  lat: number
  lng: number
}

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

// --- Geofence ----------------------------------------------------------------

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

// --- Statistik ---------------------------------------------------------------

/** KPI dashboard admin. */
export interface TripStats {
  trips_today: number
  active_trips: number
  drivers_online: number
  completed_today: number
  cancelled_today: number
  completion_rate: number
  revenue_today_idr: number
}

// --- Driver ------------------------------------------------------------------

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

// --- Pengguna ----------------------------------------------------------------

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

// --- Tarif -------------------------------------------------------------------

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

// --- Pembayaran --------------------------------------------------------------

/** Konfigurasi pembayaran yang diatur admin. */
export interface PaymentSettings {
  cash_active: boolean
  midtrans_active: boolean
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
  midtrans_server_key?: string
  midtrans_client_key?: string
  midtrans_merchant_id?: string
  midtrans_mode: MidtransMode
}

// --- Trip --------------------------------------------------------------------

/** Kutipan tarif trip. */
export interface Quote {
  pricing_id?: string
  vehicle_type?: VehicleType
  distance_km?: number
  duration_min?: number
  base_fare?: number
  distance_fare?: number
  time_fare?: number
  subtotal?: number
  surge_multiplier?: number
  surge_amount?: number
  minimum_fare?: number
  minimum_top_up?: number
  total?: number
  currency?: string
}

/** Data trip lengkap. */
export interface Trip {
  id: string
  status: TripStatus
  vehicle_type: VehicleType
  passenger_id?: string
  passenger_name?: string
  driver_id?: string | null
  driver_name?: string
  driver_phone?: string
  driver_plate?: string
  driver_point?: GeoPoint
  pickup?: GeoPoint
  pickup_address?: string
  dropoff?: GeoPoint
  dropoff_address?: string
  distance_km?: number
  duration_min?: number
  fare_idr?: number
  quote?: Quote
  payment_method?: PaymentMethod
  rating?: number | null
  rating_comment?: string
  cancel_reason?: string
  requested_at?: string
  assigned_at?: string | null
  arriving_at?: string | null
  started_at?: string | null
  completed_at?: string | null
  cancelled_at?: string | null
}

/** Halaman daftar trip. */
export interface TripPage {
  items: Trip[]
  total: number
  limit: number
  offset: number
}

/** Filter daftar trip admin. */
export interface TripFilters {
  status?: string
  vehicle_type?: VehicleType
  driver_id?: string
  from?: string
  to?: string
  limit?: number
  offset?: number
}

/** Geometri rute trip dari `GET /api/v1/trips/{tripId}/route`. */
export interface TripRoute {
  /** Jarak tempuh dalam kilometer. */
  distance_km: number
  /** Estimasi durasi dalam menit. */
  duration_min: number
  /** Rangkaian titik rute `[lat, lng]`. */
  geometry: number[][]
}

/** Titik trip aktif untuk monitoring. */
export interface ActiveTripPoint {
  trip_id: string
  status: TripStatus
  vehicle_type: VehicleType
  passenger_name?: string
  driver_name?: string
  driver_phone?: string
  driver_point?: GeoPoint
  pickup?: GeoPoint
  dropoff?: GeoPoint
  fare_idr?: number
  updated_at?: string
}

// --- Audit & pengumuman ------------------------------------------------------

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

// --- Titik penting (POI) -----------------------------------------------------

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

// --- Respons pembungkus ------------------------------------------------------

/** Respons berisi daftar sederhana. */
export interface ItemsResponse<T> {
  items: T[]
}

/** Respons audit log. */
export interface AuditResponse {
  items: AuditEntry[]
  total: number
}

// --- Realtime ----------------------------------------------------------------

/** Pesan WebSocket dari server. */
export interface RealtimeMessage {
  type: string
  trip_id?: string
  data?: unknown
  at?: string
}
