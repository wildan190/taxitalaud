<script setup lang="ts">
/**
 * Peta wilayah Kabupaten Kepulauan Talaud berbasis Leaflet + tile OpenStreetMap.
 * Gratis dan tanpa API key. Peta hanya dipasang di klien (saat `onMounted`)
 * agar aman terhadap SSR. Muat ubin peta memerlukan koneksi internet.
 */
import type { CircleMarker, LayerGroup, Map as LeafletMap } from 'leaflet'
import type { GeofenceBbox } from '~/types/api'
import type { LatLng, MapMarker } from '~/utils/map'
import { routeToLatLngs } from '~/utils/map'

const props = withDefaults(defineProps<{
  /** Polygon geofence (array cincin berisi `[lat, lng]`). */
  polygons?: number[][][]
  /** Kotak pembatas dari API; dipakai bila ada. */
  bbox?: GeofenceBbox | null
  /** Penanda yang ditampilkan. */
  markers?: MapMarker[]
  /** Geometri rute `[lat, lng]` yang digambar sebagai polyline. */
  route?: number[][]
  /** Penanda yang sedang dipilih. */
  selectedId?: string | null
  /** Batas tinggi kanvas (kelas Tailwind). */
  maxHeightClass?: string
}>(), {
  polygons: () => [],
  bbox: null,
  markers: () => [],
  route: () => [],
  selectedId: null,
  maxHeightClass: 'max-h-[520px]'
})

const emit = defineEmits<{
  /** Dipicu saat penanda dipilih. */
  select: [id: string]
}>()

/** Pusat awal peta (Melonguane, Kepulauan Talaud). */
const TALAUD_CENTER: [number, number] = [4.0068, 126.6729]
/** Zoom awal bila belum ada data untuk di-fit. */
const DEFAULT_ZOOM = 9
/** Warna dasar wilayah geofence. */
const GEOFENCE_COLOR = '#16a34a'
/** Warna garis rute trip. */
const ROUTE_COLOR = '#2563eb'

/** Warna cadangan bila variabel CSS Nuxt UI tidak ditemukan. */
const TONE_FALLBACK: Record<string, string> = {
  primary: '#EE4D2D',
  info: '#0ea5e9',
  warning: '#f59e0b',
  success: '#22c55e',
  error: '#ef4444'
}

const container = ref<HTMLDivElement | null>(null)
let map: LeafletMap | null = null
let layerGroup: LayerGroup | null = null
let leaflet: typeof import('leaflet') | null = null

/** Warna penanda per tone, dibaca dari variabel CSS Nuxt UI. */
function toneColor(tone: MapMarker['tone']): string {
  const key = tone && tone in TONE_FALLBACK ? tone : 'primary'
  const root = container.value
  if (!root) return TONE_FALLBACK[key]!
  const value = getComputedStyle(root).getPropertyValue(`--ui-${key}`).trim()
  return value || TONE_FALLBACK[key]!
}

/** Seluruh titik yang perlu masuk ke perhitungan batas peta. */
function allPoints(): LatLng[] {
  const points: LatLng[] = []
  for (const ring of props.polygons) {
    for (const pair of ring) {
      if (Array.isArray(pair) && pair.length >= 2) {
        points.push({ lat: pair[0]!, lng: pair[1]! })
      }
    }
  }
  for (const marker of props.markers) {
    points.push({ lat: marker.lat, lng: marker.lng })
  }
  for (const [lat, lng] of routeToLatLngs(props.route)) {
    points.push({ lat, lng })
  }
  return points
}

/** Menyesuaikan tampilan peta agar seluruh data terlihat. */
function fitBounds() {
  if (!map) return
  const bounds = boundsFromBBox(props.bbox) ?? boundsFromPoints(allPoints())
  map.fitBounds(
    [[bounds.minLat, bounds.minLng], [bounds.maxLat, bounds.maxLng]],
    { padding: [24, 24] }
  )
}

/** Menggambar ulang polygon geofence dan penanda dari props. */
function render() {
  const L = leaflet
  if (!L || !layerGroup) return
  layerGroup.clearLayers()

  for (const ring of props.polygons) {
    const latlngs = ring
      .filter(pair => Array.isArray(pair) && pair.length >= 2)
      .map(pair => [pair[0]!, pair[1]!] as [number, number])
    if (latlngs.length < 3) continue
    L.polygon(latlngs, {
      color: GEOFENCE_COLOR,
      weight: 2,
      opacity: 0.6,
      fillColor: GEOFENCE_COLOR,
      fillOpacity: 0.1
    }).addTo(layerGroup)
  }

  const routePoints = routeToLatLngs(props.route)
  if (routePoints.length >= 2) {
    L.polyline(routePoints, {
      color: ROUTE_COLOR,
      weight: 4,
      opacity: 0.85
    }).addTo(layerGroup)
  }

  for (const marker of props.markers) {
    const selected = marker.id === props.selectedId
    const color = toneColor(marker.tone)
    if (selected) {
      L.circleMarker([marker.lat, marker.lng], {
        radius: 16,
        stroke: false,
        fillColor: color,
        fillOpacity: 0.18
      }).addTo(layerGroup)
    }
    const dot: CircleMarker = L.circleMarker([marker.lat, marker.lng], {
      radius: selected ? 8 : 6,
      color: '#ffffff',
      weight: 2,
      fillColor: color,
      fillOpacity: 1
    }).addTo(layerGroup)
    dot.bindTooltip(marker.label ?? marker.id, { direction: 'top' })
    dot.on('click', () => emit('select', marker.id))
  }

  fitBounds()
}

/** Inisialisasi peta (hanya sekali, di klien). */
async function initMap() {
  if (map || !container.value) return
  const L = await import('leaflet')
  leaflet = L
  map = L.map(container.value, { zoomControl: true }).setView(TALAUD_CENTER, DEFAULT_ZOOM)
  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
    maxZoom: 19,
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'
  }).addTo(map)
  layerGroup = L.layerGroup().addTo(map)
  render()
}

onMounted(async () => {
  await nextTick()
  await initMap()
  // Pastikan ukuran kanvas terbaca setelah layout selesai.
  map?.invalidateSize()
})

onBeforeUnmount(() => {
  map?.remove()
  map = null
  layerGroup = null
  leaflet = null
})

// Gambar ulang saat data berubah.
watch(
  () => [props.polygons, props.bbox, props.markers, props.route, props.selectedId],
  () => render(),
  { deep: true }
)
</script>

<template>
  <div class="rounded-2xl border border-default bg-elevated/30 p-3">
    <div class="mb-2 flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <UIcon
          name="i-lucide-map"
          class="size-4 text-primary"
        />
        <span class="text-sm font-medium text-highlighted">Peta Talaud</span>
      </div>
      <span class="text-xs text-dimmed tabular-nums">
        {{ markers.length }} penanda
      </span>
    </div>

    <div
      ref="container"
      :class="['z-0 w-full h-[420px] overflow-hidden rounded-xl border border-default', maxHeightClass]"
      role="img"
      aria-label="Peta wilayah Kabupaten Kepulauan Talaud"
    />

    <p class="mt-2 text-xs text-dimmed">
      Peta &copy; OpenStreetMap. Polygon menandai batas wilayah; titik menandai posisi driver/trip aktif; garis menandai rute trip.
    </p>
  </div>
</template>
