/**
 * Fungsi pemformatan murni (tanpa efek samping) untuk tampilan admin.
 * Semua label memakai Bahasa Indonesia dan mudah diuji unit.
 */
import type {
  AnnouncementAudience,
  AnnouncementSeverity,
  DiscountType,
  DriverStatus,
  PaymentMethod,
  PoiCategory,
  TopUpStatus,
  TripStatus,
  VehicleType,
  Voucher
} from '../types/api'

/** Zona waktu Kabupaten Kepulauan Talaud (WITA, UTC+8). */
const TALAUD_TIMEZONE = 'Asia/Makassar'

/** Locale Bahasa Indonesia. */
const LOCALE = 'id-ID'

/**
 * Memformat angka menjadi teks Rupiah tanpa desimal.
 * Nilai tidak valid / kosong dianggap 0.
 */
export function formatRupiah(value?: number | null): string {
  const amount = typeof value === 'number' && Number.isFinite(value) ? value : 0
  const formatted = new Intl.NumberFormat(LOCALE, { maximumFractionDigits: 0 }).format(amount)
  return `Rp ${formatted}`
}

/**
 * Memformat persentase dari rasio (0..1) atau angka persen.
 * Contoh: 0.87 menjadi "87%".
 */
export function formatPercent(ratio?: number | null, fractionDigits = 0): string {
  const value = typeof ratio === 'number' && Number.isFinite(ratio) ? ratio : 0
  const percent = new Intl.NumberFormat(LOCALE, {
    minimumFractionDigits: fractionDigits,
    maximumFractionDigits: fractionDigits
  }).format(value * 100)
  return `${percent}%`
}

/**
 * Memformat tanggal-waktu ISO menjadi teks ringkas Bahasa Indonesia
 * pada zona waktu Talaud. Mengembalikan "-" bila kosong / tidak valid.
 */
export function formatDateTime(value?: string | null): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return new Intl.DateTimeFormat(LOCALE, {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
    timeZone: TALAUD_TIMEZONE
  }).format(date)
}

/**
 * Memformat pasangan koordinat menjadi teks "lat, lng" dengan 4 desimal.
 * Mengembalikan "-" bila koordinat tidak lengkap / tidak valid.
 */
export function formatCoordinate(lat?: number | null, lng?: number | null): string {
  if (typeof lat !== 'number' || typeof lng !== 'number') return '-'
  if (!Number.isFinite(lat) || !Number.isFinite(lng)) return '-'
  return `${lat.toFixed(4)}, ${lng.toFixed(4)}`
}

/** Label Bahasa Indonesia untuk status trip. */
export function tripStatusLabel(status?: TripStatus | string | null): string {
  switch (status) {
    case 'REQUESTED':
      return 'Diminta'
    case 'DRIVER_ASSIGNED':
      return 'Driver Ditugaskan'
    case 'DRIVER_ARRIVING':
      return 'Driver Menuju Lokasi'
    case 'IN_PROGRESS':
      return 'Dalam Perjalanan'
    case 'COMPLETED':
      return 'Selesai'
    case 'CANCELLED':
      return 'Dibatalkan'
    default:
      return '-'
  }
}

/** Warna badge Nuxt UI untuk status trip. */
export function tripStatusColor(status?: TripStatus | string | null): 'neutral' | 'info' | 'warning' | 'success' | 'error' {
  switch (status) {
    case 'REQUESTED':
      return 'neutral'
    case 'DRIVER_ASSIGNED':
    case 'DRIVER_ARRIVING':
      return 'info'
    case 'IN_PROGRESS':
      return 'warning'
    case 'COMPLETED':
      return 'success'
    case 'CANCELLED':
      return 'error'
    default:
      return 'neutral'
  }
}

/** Label Bahasa Indonesia untuk status driver. */
export function driverStatusLabel(status?: DriverStatus | string | null): string {
  switch (status) {
    case 'PENDING':
      return 'Menunggu Verifikasi'
    case 'APPROVED':
      return 'Disetujui'
    case 'REJECTED':
      return 'Ditolak'
    case 'SUSPENDED':
      return 'Ditangguhkan'
    default:
      return '-'
  }
}

/** Warna badge Nuxt UI untuk status driver. */
export function driverStatusColor(status?: DriverStatus | string | null): 'neutral' | 'info' | 'warning' | 'success' | 'error' {
  switch (status) {
    case 'PENDING':
      return 'warning'
    case 'APPROVED':
      return 'success'
    case 'REJECTED':
      return 'error'
    case 'SUSPENDED':
      return 'neutral'
    default:
      return 'neutral'
  }
}

/** Label Bahasa Indonesia untuk jenis layanan. */
export function vehicleTypeLabel(type?: VehicleType | string | null): string {
  switch (type) {
    case 'TAXI':
      return 'Taksi'
    case 'OJEK':
      return 'Ojek'
    default:
      return '-'
  }
}

/** Label Bahasa Indonesia untuk metode pembayaran. */
export function paymentMethodLabel(method?: PaymentMethod | string | null): string {
  switch (method) {
    case 'CASH':
      return 'Tunai'
    case 'MIDTRANS':
      return 'Midtrans'
    default:
      return '-'
  }
}

/** Ikon Lucide untuk metode pembayaran. */
export function paymentMethodIcon(method?: PaymentMethod | string | null): string {
  switch (method) {
    case 'CASH':
      return 'i-lucide-banknote'
    case 'MIDTRANS':
      return 'i-lucide-credit-card'
    default:
      return 'i-lucide-wallet'
  }
}

/** Label Bahasa Indonesia untuk penerima pengumuman. */
export function audienceLabel(audience?: AnnouncementAudience | string | null): string {
  switch (audience) {
    case 'ALL':
      return 'Semua'
    case 'PASSENGER':
      return 'Penumpang'
    case 'DRIVER':
      return 'Driver'
    default:
      return '-'
  }
}

/** Label Bahasa Indonesia untuk tingkat kepentingan pengumuman. */
export function severityLabel(severity?: AnnouncementSeverity | string | null): string {
  switch (severity) {
    case 'INFO':
      return 'Informasi'
    case 'WARNING':
      return 'Peringatan'
    case 'CRITICAL':
      return 'Kritis'
    default:
      return '-'
  }
}

/** Warna badge Nuxt UI untuk tingkat kepentingan pengumuman. */
export function severityColor(severity?: AnnouncementSeverity | string | null): 'neutral' | 'info' | 'warning' | 'error' {
  switch (severity) {
    case 'INFO':
      return 'info'
    case 'WARNING':
      return 'warning'
    case 'CRITICAL':
      return 'error'
    default:
      return 'neutral'
  }
}

/** Label Bahasa Indonesia untuk kategori titik penting (POI). */
export function poiCategoryLabel(category?: PoiCategory | string | null): string {
  switch (category) {
    case 'PORT':
      return 'Pelabuhan'
    case 'AIRPORT':
      return 'Bandara'
    case 'MARKET':
      return 'Pasar'
    case 'HOSPITAL':
      return 'Rumah Sakit'
    case 'SCHOOL':
      return 'Sekolah'
    case 'GOVERNMENT':
      return 'Pemerintahan'
    case 'HOTEL':
      return 'Hotel'
    case 'TOURISM':
      return 'Wisata'
    case 'TERMINAL':
      return 'Terminal'
    default:
      return '-'
  }
}

/** Warna badge Nuxt UI untuk kategori titik penting (POI). */
export function poiCategoryColor(category?: PoiCategory | string | null): 'neutral' | 'info' | 'warning' | 'success' | 'error' {
  switch (category) {
    case 'PORT':
      return 'info'
    case 'AIRPORT':
      return 'info'
    case 'MARKET':
      return 'warning'
    case 'HOSPITAL':
      return 'error'
    case 'SCHOOL':
      return 'neutral'
    case 'GOVERNMENT':
      return 'neutral'
    case 'HOTEL':
      return 'success'
    case 'TOURISM':
      return 'success'
    case 'TERMINAL':
      return 'neutral'
    default:
      return 'neutral'
  }
}

/** Label Bahasa Indonesia untuk jenis diskon voucher. */
export function discountTypeLabel(type?: DiscountType | string | null): string {
  switch (type) {
    case 'PERCENT':
      return 'Persen'
    case 'AMOUNT':
      return 'Nominal'
    default:
      return '-'
  }
}

/** Warna badge Nuxt UI untuk jenis diskon voucher. */
export function discountTypeColor(type?: DiscountType | string | null): 'neutral' | 'info' | 'warning' | 'success' | 'error' {
  switch (type) {
    case 'PERCENT':
      return 'info'
    case 'AMOUNT':
      return 'success'
    default:
      return 'neutral'
  }
}

/** Ringkasan nilai potongan voucher, mis. "20%" atau "Rp 15.000". */
export function voucherValueLabel(voucher: Pick<Voucher, 'discount_type' | 'discount_value'>): string {
  if (voucher.discount_type === 'PERCENT') return `${voucher.discount_value}%`
  return formatRupiah(voucher.discount_value)
}

/** Label Bahasa Indonesia untuk status top-up saldo dompet. */
export function topUpStatusLabel(status?: TopUpStatus | string | null): string {
  switch (status) {
    case 'PENDING':
      return 'Menunggu'
    case 'PAID':
      return 'Berhasil'
    case 'FAILED':
      return 'Gagal'
    default:
      return '-'
  }
}

/** Warna badge Nuxt UI untuk status top-up saldo dompet. */
export function topUpStatusColor(status?: TopUpStatus | string | null): 'neutral' | 'info' | 'warning' | 'success' | 'error' {
  switch (status) {
    case 'PENDING':
      return 'warning'
    case 'PAID':
      return 'success'
    case 'FAILED':
      return 'error'
    default:
      return 'neutral'
  }
}
