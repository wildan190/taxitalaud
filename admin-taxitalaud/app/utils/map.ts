/**
 * Proyeksi koordinat sederhana untuk peta SVG wilayah Talaud.
 * Fungsi-fungsi di sini murni (tanpa efek samping) sehingga mudah diuji unit.
 *
 * Catatan geografis: pada lintang Talaud (~4°LU) jarak 1° lintang hampir sama
 * dengan 1° bujur (cos 4° ≈ 0.998), sehingga skala bujur dan lintang dianggap
 * identik tanpa distorsi yang berarti.
 */

/** Titik koordinat geografis. */
export interface LatLng {
  lat: number
  lng: number
}

/** Kotak pembatas peta dalam derajat. */
export interface MapBounds {
  minLat: number
  minLng: number
  maxLat: number
  maxLng: number
}

/** Titik hasil proyeksi pada bidang SVG. */
export interface ProjectedPoint {
  x: number
  y: number
}

/** Penanda pada peta (driver atau titik trip). */
export interface MapMarker {
  /** Identitas unik penanda. */
  id: string
  /** Lintang. */
  lat: number
  /** Bujur. */
  lng: number
  /** Label tooltip. */
  label?: string
  /** Warna semantik penanda. */
  tone?: 'primary' | 'info' | 'warning' | 'success' | 'error'
}

/** Lebar tetap kanvas SVG (tinggi dihitung dari rasio rentang koordinat). */
export const MAP_VIEW_WIDTH = 1000

/** Rentang minimum (derajat) agar titik tunggal tetap menghasilkan skala sah. */
const MIN_SPAN = 0.02

/**
 * Menghitung ukuran kotak pembatas dari sekumpulan titik,
 * dengan penambahan margin agar penanda tidak menempel tepi peta.
 */
export function boundsFromPoints(points: LatLng[], paddingRatio = 0.08): MapBounds {
  if (points.length === 0) {
    return { minLat: -1, minLng: -1, maxLat: 1, maxLng: 1 }
  }

  let minLat = Number.POSITIVE_INFINITY
  let maxLat = Number.NEGATIVE_INFINITY
  let minLng = Number.POSITIVE_INFINITY
  let maxLng = Number.NEGATIVE_INFINITY

  for (const point of points) {
    if (!Number.isFinite(point.lat) || !Number.isFinite(point.lng)) continue
    minLat = Math.min(minLat, point.lat)
    maxLat = Math.max(maxLat, point.lat)
    minLng = Math.min(minLng, point.lng)
    maxLng = Math.max(maxLng, point.lng)
  }

  if (!Number.isFinite(minLat) || !Number.isFinite(minLng)) {
    return { minLat: -1, minLng: -1, maxLat: 1, maxLng: 1 }
  }

  const latPad = Math.max((maxLat - minLat) * paddingRatio, MIN_SPAN)
  const lngPad = Math.max((maxLng - minLng) * paddingRatio, MIN_SPAN)

  return {
    minLat: minLat - latPad,
    minLng: minLng - lngPad,
    maxLat: maxLat + latPad,
    maxLng: maxLng + lngPad
  }
}

/**
 * Mengubah kotak pembatas API menjadi kotak pembatas peta.
 * Mengembalikan `null` bila nilai tidak lengkap.
 */
export function boundsFromBBox(bbox?: {
  min_lat: number
  min_lng: number
  max_lat: number
  max_lng: number
} | null): MapBounds | null {
  if (!bbox) return null
  const { min_lat: minLat, min_lng: minLng, max_lat: maxLat, max_lng: maxLng } = bbox
  if (![minLat, minLng, maxLat, maxLng].every(Number.isFinite)) return null
  if (maxLat <= minLat || maxLng <= minLng) return null
  return { minLat, minLng, maxLat, maxLng }
}

/**
 * Menghitung tinggi kanvas SVG agar skala horizontal dan vertikal konsisten.
 */
export function mapViewHeight(bounds: MapBounds, width = MAP_VIEW_WIDTH): number {
  const latSpan = Math.max(bounds.maxLat - bounds.minLat, MIN_SPAN)
  const lngSpan = Math.max(bounds.maxLng - bounds.minLng, MIN_SPAN)
  return Math.round((width * latSpan) / lngSpan)
}

/**
 * Memproyeksikan satu koordinat ke bidang SVG.
 * Sumbu Y dibalik karena lintang membesar ke arah utara.
 */
export function projectPoint(
  point: LatLng,
  bounds: MapBounds,
  width = MAP_VIEW_WIDTH,
  height = mapViewHeight(bounds, width)
): ProjectedPoint {
  const lngSpan = Math.max(bounds.maxLng - bounds.minLng, MIN_SPAN)
  const latSpan = Math.max(bounds.maxLat - bounds.minLat, MIN_SPAN)
  return {
    x: ((point.lng - bounds.minLng) / lngSpan) * width,
    y: ((bounds.maxLat - point.lat) / latSpan) * height
  }
}

/**
 * Menyaring geometri rute `[lat, lng]` menjadi daftar titik valid
 * yang siap digambar sebagai polyline. Titik tidak lengkap / tidak valid dibuang.
 */
export function routeToLatLngs(geometry?: ReadonlyArray<ReadonlyArray<number>> | null): [number, number][] {
  if (!geometry) return []
  const points: [number, number][] = []
  for (const pair of geometry) {
    if (!Array.isArray(pair) || pair.length < 2) continue
    const lat = pair[0]
    const lng = pair[1]
    if (typeof lat !== 'number' || typeof lng !== 'number') continue
    if (!Number.isFinite(lat) || !Number.isFinite(lng)) continue
    points.push([lat, lng])
  }
  return points
}

/**
 * Menyusun atribut `d` sebuah path SVG dari cincin koordinat `[lat, lng]`.
 * Mengembalikan string kosong bila cincin tidak berisi minimal 3 titik.
 */
export function buildRingPath(
  ring: number[][],
  bounds: MapBounds,
  width = MAP_VIEW_WIDTH,
  height = mapViewHeight(bounds, width)
): string {
  const points = ring
    .filter((pair): pair is [number, number] => Array.isArray(pair) && pair.length >= 2)
    .map(([lat, lng]) => projectPoint({ lat, lng }, bounds, width, height))

  if (points.length < 3) return ''

  return points
    .map((point, index) => `${index === 0 ? 'M' : 'L'}${point.x.toFixed(1)},${point.y.toFixed(1)}`)
    .join(' ') + ' Z'
}
