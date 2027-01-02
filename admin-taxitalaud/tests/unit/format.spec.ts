import { describe, expect, it } from 'vitest'
import {
  audienceLabel,
  discountTypeColor,
  discountTypeLabel,
  driverStatusColor,
  driverStatusLabel,
  formatCoordinate,
  formatDateTime,
  formatPercent,
  formatRupiah,
  poiCategoryColor,
  poiCategoryLabel,
  severityColor,
  severityLabel,
  topUpStatusColor,
  topUpStatusLabel,
  tripStatusColor,
  tripStatusLabel,
  vehicleTypeLabel,
  voucherValueLabel
} from '~/utils/format'

describe('formatRupiah', () => {
  it('memformat angka dengan pemisah ribuan id-ID', () => {
    expect(formatRupiah(15000)).toBe('Rp 15.000')
    expect(formatRupiah(1250000)).toBe('Rp 1.250.000')
  })

  it('memperlakukan nilai kosong/tidak valid sebagai 0', () => {
    expect(formatRupiah(undefined)).toBe('Rp 0')
    expect(formatRupiah(null)).toBe('Rp 0')
    expect(formatRupiah(Number.NaN)).toBe('Rp 0')
  })
})

describe('formatPercent', () => {
  it('mengubah rasio menjadi persen bulat', () => {
    expect(formatPercent(0.87)).toBe('87%')
  })

  it('mendukung jumlah desimal tertentu', () => {
    expect(formatPercent(0.5, 1)).toBe('50,0%')
  })

  it('mengembalikan 0% untuk nilai kosong', () => {
    expect(formatPercent(undefined)).toBe('0%')
  })
})

describe('formatDateTime', () => {
  it('mengembalikan "-" untuk nilai kosong atau tidak valid', () => {
    expect(formatDateTime(undefined)).toBe('-')
    expect(formatDateTime(null)).toBe('-')
    expect(formatDateTime('bukan-tanggal')).toBe('-')
  })

  it('memformat stempel waktu pada zona waktu Talaud (WITA)', () => {
    // 2026-01-15T02:30:00Z == 10:30 WITA pada tanggal yang sama.
    const formatted = formatDateTime('2026-01-15T02:30:00Z')
    expect(formatted).toContain('2026')
    expect(formatted).toContain('Jan')
    expect(formatted).toContain('10')
  })
})

describe('formatCoordinate', () => {
  it('memformat koordinat dengan 4 desimal', () => {
    expect(formatCoordinate(1.23456, 126.65432)).toBe('1.2346, 126.6543')
  })

  it('mengembalikan "-" bila koordinat tidak lengkap', () => {
    expect(formatCoordinate(undefined, 126)).toBe('-')
    expect(formatCoordinate(1.2, undefined)).toBe('-')
    expect(formatCoordinate(Number.NaN, 126)).toBe('-')
  })
})

describe('label & warna status trip', () => {
  it('menerjemahkan status trip ke Bahasa Indonesia', () => {
    expect(tripStatusLabel('IN_PROGRESS')).toBe('Dalam Perjalanan')
    expect(tripStatusLabel('COMPLETED')).toBe('Selesai')
    expect(tripStatusLabel('CANCELLED')).toBe('Dibatalkan')
    expect(tripStatusLabel('TIDAK_DIKENAL')).toBe('-')
  })

  it('memetakan status trip ke warna badge', () => {
    expect(tripStatusColor('COMPLETED')).toBe('success')
    expect(tripStatusColor('CANCELLED')).toBe('error')
    expect(tripStatusColor('IN_PROGRESS')).toBe('warning')
  })
})

describe('label & warna status driver', () => {
  it('menerjemahkan status driver ke Bahasa Indonesia', () => {
    expect(driverStatusLabel('PENDING')).toBe('Menunggu Verifikasi')
    expect(driverStatusLabel('APPROVED')).toBe('Disetujui')
    expect(driverStatusColor('APPROVED')).toBe('success')
    expect(driverStatusColor('REJECTED')).toBe('error')
  })
})

describe('label jenis layanan', () => {
  it('menerjemahkan jenis layanan ke Bahasa Indonesia', () => {
    expect(vehicleTypeLabel('TAXI')).toBe('Taksi')
    expect(vehicleTypeLabel('OJEK')).toBe('Ojek')
    expect(vehicleTypeLabel('LAINNYA')).toBe('-')
  })
})

describe('label & warna pengumuman', () => {
  it('menerjemahkan penerima dan tingkat kepentingan', () => {
    expect(audienceLabel('ALL')).toBe('Semua')
    expect(audienceLabel('DRIVER')).toBe('Driver')
    expect(severityLabel('CRITICAL')).toBe('Kritis')
    expect(severityColor('CRITICAL')).toBe('error')
    expect(severityColor('WARNING')).toBe('warning')
  })
})

describe('label & warna kategori POI', () => {
  it('menerjemahkan kategori POI ke Bahasa Indonesia', () => {
    expect(poiCategoryLabel('PORT')).toBe('Pelabuhan')
    expect(poiCategoryLabel('AIRPORT')).toBe('Bandara')
    expect(poiCategoryLabel('MARKET')).toBe('Pasar')
    expect(poiCategoryLabel('TIDAK_DIKENAL')).toBe('-')
  })

  it('memetakan kategori POI ke warna badge', () => {
    expect(poiCategoryColor('HOSPITAL')).toBe('error')
    expect(poiCategoryColor('TOURISM')).toBe('success')
    expect(poiCategoryColor('PORT')).toBe('info')
  })
})

describe('label & warna voucher', () => {
  it('menerjemahkan jenis diskon ke Bahasa Indonesia', () => {
    expect(discountTypeLabel('PERCENT')).toBe('Persen')
    expect(discountTypeLabel('AMOUNT')).toBe('Nominal')
    expect(discountTypeLabel('TIDAK_DIKENAL')).toBe('-')
  })

  it('memetakan jenis diskon ke warna badge', () => {
    expect(discountTypeColor('PERCENT')).toBe('info')
    expect(discountTypeColor('AMOUNT')).toBe('success')
    expect(discountTypeColor('TIDAK_DIKENAL')).toBe('neutral')
  })

  it('meringkas nilai potongan voucher', () => {
    expect(voucherValueLabel({ discount_type: 'PERCENT', discount_value: 20 })).toBe('20%')
    expect(voucherValueLabel({ discount_type: 'AMOUNT', discount_value: 15000 })).toBe('Rp 15.000')
  })
})

describe('label & warna status top-up', () => {
  it('menerjemahkan status top-up ke Bahasa Indonesia', () => {
    expect(topUpStatusLabel('PENDING')).toBe('Menunggu')
    expect(topUpStatusLabel('PAID')).toBe('Berhasil')
    expect(topUpStatusLabel('FAILED')).toBe('Gagal')
    expect(topUpStatusLabel('TIDAK_DIKENAL')).toBe('-')
  })

  it('memetakan status top-up ke warna badge', () => {
    expect(topUpStatusColor('PENDING')).toBe('warning')
    expect(topUpStatusColor('PAID')).toBe('success')
    expect(topUpStatusColor('FAILED')).toBe('error')
    expect(topUpStatusColor('TIDAK_DIKENAL')).toBe('neutral')
  })
})
