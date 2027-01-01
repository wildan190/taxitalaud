/**
 * Fungsi murni terkait data titik penting (POI) untuk panel admin.
 * Tanpa efek samping sehingga mudah diuji unit.
 */
import type { Poi } from '~/types/api'

/**
 * Menyusun daftar nama pulau unik (terurut abjad) dari kumpulan POI.
 * Nilai kosong/spasi dibuang dan duplikat digabungkan.
 */
export function uniqueIslands(pois: ReadonlyArray<Pick<Poi, 'island'>>): string[] {
  const islands = new Set<string>()
  for (const poi of pois) {
    const island = poi.island?.trim()
    if (island) islands.add(island)
  }
  return [...islands].sort((a, b) => a.localeCompare(b, 'id'))
}
