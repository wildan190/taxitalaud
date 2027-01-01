import { describe, expect, it } from 'vitest'
import {
  MAP_VIEW_WIDTH,
  boundsFromBBox,
  boundsFromPoints,
  buildRingPath,
  mapViewHeight,
  projectPoint,
  routeToLatLngs
} from '~/utils/map'
import type { MapBounds } from '~/utils/map'

/** Kotak pembatas 1° x 1° untuk pengujian proyeksi. */
const UNIT_BOUNDS: MapBounds = { minLat: 0, minLng: 0, maxLat: 1, maxLng: 1 }

describe('boundsFromPoints', () => {
  it('mengembalikan rentang default untuk daftar kosong', () => {
    expect(boundsFromPoints([])).toEqual({ minLat: -1, minLng: -1, maxLat: 1, maxLng: 1 })
  })

  it('menambahkan margin minimum untuk satu titik', () => {
    const bounds = boundsFromPoints([{ lat: 4, lng: 126 }])
    expect(bounds.minLat).toBeCloseTo(4 - 0.02, 6)
    expect(bounds.maxLat).toBeCloseTo(4 + 0.02, 6)
    expect(bounds.minLng).toBeCloseTo(126 - 0.02, 6)
    expect(bounds.maxLng).toBeCloseTo(126 + 0.02, 6)
  })

  it('mengabaikan titik tidak valid', () => {
    const bounds = boundsFromPoints([
      { lat: 4, lng: 126 },
      { lat: Number.NaN, lng: Number.POSITIVE_INFINITY }
    ])
    expect(bounds.minLat).toBeLessThan(4)
    expect(bounds.maxLat).toBeGreaterThan(4)
  })
})

describe('boundsFromBBox', () => {
  it('mengubah bbox API menjadi batas peta', () => {
    expect(boundsFromBBox({ min_lat: 1, min_lng: 2, max_lat: 3, max_lng: 4 }))
      .toEqual({ minLat: 1, minLng: 2, maxLat: 3, maxLng: 4 })
  })

  it('mengembalikan null untuk bbox kosong atau tidak valid', () => {
    expect(boundsFromBBox(null)).toBeNull()
    expect(boundsFromBBox(undefined)).toBeNull()
    expect(boundsFromBBox({ min_lat: 3, min_lng: 2, max_lat: 1, max_lng: 4 })).toBeNull()
  })
})

describe('mapViewHeight', () => {
  it('mempertahankan skala kuadrat untuk rentang sama', () => {
    expect(mapViewHeight(UNIT_BOUNDS, 1000)).toBe(1000)
  })

  it('menyesuaikan tinggi terhadap rasio rentang', () => {
    expect(mapViewHeight({ minLat: 0, minLng: 0, maxLat: 2, maxLng: 1 }, 1000)).toBe(2000)
  })
})

describe('projectPoint', () => {
  it('memetakan sudut-sudut kotak pembatas ke tepi kanvas', () => {
    expect(projectPoint({ lat: 1, lng: 0 }, UNIT_BOUNDS)).toEqual({ x: 0, y: 0 })
    expect(projectPoint({ lat: 0, lng: 1 }, UNIT_BOUNDS)).toEqual({ x: MAP_VIEW_WIDTH, y: 1000 })
  })

  it('membalik sumbu Y (lintang membesar ke atas)', () => {
    const lower = projectPoint({ lat: 0.25, lng: 0 }, UNIT_BOUNDS)
    const upper = projectPoint({ lat: 0.75, lng: 0 }, UNIT_BOUNDS)
    expect(upper.y).toBeLessThan(lower.y)
  })
})

describe('buildRingPath', () => {
  it('mengembalikan string kosong bila titik kurang dari tiga', () => {
    expect(buildRingPath([[0, 0], [1, 1]], UNIT_BOUNDS)).toBe('')
  })

  it('menyusun path SVG tertutup', () => {
    const path = buildRingPath([[0, 0], [1, 0], [1, 1]], UNIT_BOUNDS)
    expect(path.startsWith('M')).toBe(true)
    expect(path.endsWith('Z')).toBe(true)
  })
})

describe('routeToLatLngs', () => {
  it('meneruskan pasangan koordinat yang valid', () => {
    expect(routeToLatLngs([[4.01, 126.68], [4.02, 126.69]])).toEqual([[4.01, 126.68], [4.02, 126.69]])
  })

  it('membuang titik tidak lengkap atau tidak valid', () => {
    expect(routeToLatLngs([[4.01, 126.68], [4.02], [Number.NaN, 126.69]])).toEqual([[4.01, 126.68]])
  })

  it('mengembalikan daftar kosong bila geometry kosong', () => {
    expect(routeToLatLngs(undefined)).toEqual([])
    expect(routeToLatLngs(null)).toEqual([])
    expect(routeToLatLngs([])).toEqual([])
  })
})
