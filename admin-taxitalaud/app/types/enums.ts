/**
 * Enum dasar yang mereplikasi kontrak API Taxi Talaud
 * (lihat `api-go/docs/openapi.yaml`, bagian `components.schemas`).
 */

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

/** Jenis potongan voucher. `PERCENT` memotong persen, `AMOUNT` nominal rupiah. */
export type DiscountType = 'PERCENT' | 'AMOUNT'
