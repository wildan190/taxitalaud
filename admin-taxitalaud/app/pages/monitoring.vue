<script setup lang="ts">
/**
 * Monitoring trip aktif: peta Talaud + daftar trip berjalan,
 * diperbarui otomatis dari kanal WebSocket admin.
 */
import type { ActiveTripPoint, TripStatus, VehicleType } from '~/types/api'
import type { MapMarker } from '~/utils/map'
import { uniqueIslands } from '~/utils/poi'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Monitoring',
  pageDescription: 'Posisi driver dan trip aktif di Kepulauan Talaud'
})

/** Jeda minimum antar penyegaran otomatis (ms). */
const REALTIME_THROTTLE_MS = 1500

/**
 * Penanda opsi "semua" pada dropdown filter.
 * reka-ui menolak `value` berupa string kosong, sehingga dipakai penanda
 * khusus yang diperlakukan sebagai "tanpa filter".
 */
const ALL_OPTION = '__semua__'

/** Nilai filter status: salah satu status trip atau penanda "semua". */
type StatusFilter = TripStatus | typeof ALL_OPTION
/** Nilai filter layanan: salah satu jenis layanan atau penanda "semua". */
type VehicleFilter = VehicleType | typeof ALL_OPTION

const api = useApi()

/**
 * Filter pulau dikirim ke server sebagai query param `island`,
 * sedangkan filter status & layanan disaring di sisi klien.
 */
const islandFilter = ref<string>(ALL_OPTION)

const {
  data,
  pending,
  error,
  refresh
} = useAsyncData(
  'admin-monitoring',
  () => api.getMonitoringTrips(200, islandFilter.value === ALL_OPTION ? undefined : islandFilter.value),
  { default: () => ({ items: [] }), watch: [islandFilter] }
)

const { data: geofence } = useAsyncData(
  'admin-monitoring-geofence',
  () => api.getGeofence()
)

// Daftar POI diambil untuk menghimpun pilihan pulau. Daftar admin kini
// terpaginasi, sehingga dipakai limit tinggi agar seluruh pulau terwakili.
const { data: poiData } = useAsyncData(
  'admin-monitoring-pois',
  () => api.listPois({ limit: 200 }),
  { default: () => ({ items: [], total: 0, limit: 200, offset: 0 }) }
)

/** Pilihan pulau: opsi "semua" diikuti pulau unik dari data POI. */
const islandOptions = computed<{ label: string, value: string }[]>(() => [
  { label: 'Semua pulau', value: ALL_OPTION },
  ...uniqueIslands(poiData.value?.items ?? []).map(island => ({ label: island, value: island }))
])

/** Filter sisi klien agar tidak membebani server. */
const statusFilter = ref<StatusFilter>(ALL_OPTION)
const vehicleFilter = ref<VehicleFilter>(ALL_OPTION)
const autoRefresh = ref(true)
const selectedTripId = ref<string | null>(null)
const lastEventType = ref<string | null>(null)
const lastEventAt = ref<string | null>(null)

/** Penjadwal penyegaran agar pesan bertubi tidak memicu banyak permintaan. */
let refreshTimer: ReturnType<typeof setTimeout> | null = null

/** Meminta satu kali penyegaran dengan penundaan. */
function scheduleRefresh() {
  if (refreshTimer) return
  refreshTimer = setTimeout(() => {
    refreshTimer = null
    refresh()
  }, REALTIME_THROTTLE_MS)
}

const { connected } = useRealtime((message) => {
  lastEventType.value = message.type
  lastEventAt.value = message.at ?? new Date().toISOString()
  if (autoRefresh.value) scheduleRefresh()
})

onBeforeUnmount(() => {
  if (refreshTimer) clearTimeout(refreshTimer)
})

/** Seluruh trip aktif dari server. */
const trips = computed<ActiveTripPoint[]>(() => data.value?.items ?? [])

/** Pilihan status trip aktif. */
const statusOptions: { label: string, value: StatusFilter }[] = [
  { label: 'Semua status aktif', value: ALL_OPTION },
  { label: 'Driver Ditugaskan', value: 'DRIVER_ASSIGNED' },
  { label: 'Driver Menuju Lokasi', value: 'DRIVER_ARRIVING' },
  { label: 'Dalam Perjalanan', value: 'IN_PROGRESS' }
]

/** Pilihan jenis layanan. */
const vehicleOptions: { label: string, value: VehicleFilter }[] = [
  { label: 'Semua layanan', value: ALL_OPTION },
  { label: 'Taksi', value: 'TAXI' },
  { label: 'Ojek', value: 'OJEK' }
]

/** Trip aktif setelah filter klien. */
const filteredTrips = computed(() => trips.value.filter((trip) => {
  if (statusFilter.value !== ALL_OPTION && trip.status !== statusFilter.value) return false
  if (vehicleFilter.value !== ALL_OPTION && trip.vehicle_type !== vehicleFilter.value) return false
  return true
}))

/** Trip yang sedang dipilih untuk ditonjolkan di peta. */
const selectedTrip = computed(() => filteredTrips.value.find(trip => trip.trip_id === selectedTripId.value) ?? null)

/** Penanda driver untuk seluruh trip yang lolos filter. */
const markers = computed<MapMarker[]>(() => {
  const list: MapMarker[] = []
  for (const trip of filteredTrips.value) {
    const point = trip.driver_point
    if (!point) continue
    list.push({
      id: trip.trip_id,
      lat: point.lat,
      lng: point.lng,
      label: `${trip.driver_name || 'Driver'} · ${tripStatusLabel(trip.status)}`,
      tone: trip.status === 'IN_PROGRESS' ? 'warning' : 'info'
    })
  }

  const selected = selectedTrip.value
  if (selected) {
    list.push({
      id: 'pickup',
      lat: selected.pickup?.lat ?? 0,
      lng: selected.pickup?.lng ?? 0,
      label: `Jemput · ${selected.passenger_name || 'Penumpang'}`,
      tone: 'primary'
    })
    list.push({
      id: 'dropoff',
      lat: selected.dropoff?.lat ?? 0,
      lng: selected.dropoff?.lng ?? 0,
      label: `Tujuan · ${selected.passenger_name || 'Penumpang'}`,
      tone: 'success'
    })
  }

  return list.filter(marker => Number.isFinite(marker.lat) && Number.isFinite(marker.lng))
})

// Rute trip terpilih dimuat ulang setiap kali pilihan berubah.
const { data: routeData } = useAsyncData(
  'admin-monitoring-route',
  () => selectedTripId.value ? api.getTripRoute(selectedTripId.value) : Promise.resolve(null),
  { watch: [selectedTripId], default: () => null }
)

/** Geometri rute `[lat, lng]` trip terpilih untuk digambar di peta. */
const routeGeometry = computed<number[][]>(() => routeData.value?.geometry ?? [])

/** Memilih trip dari peta maupun tabel. */
function selectTrip(id: string) {
  selectedTripId.value = selectedTripId.value === id ? null : id
}
</script>

<template>
  <div class="space-y-6">
    <UCard>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-3">
          <div class="flex items-center gap-2">
            <span
              class="size-2 rounded-full"
              :class="connected ? 'bg-success' : 'bg-error'"
              aria-hidden="true"
            />
            <span class="text-xs text-muted">
              {{ connected ? 'Realtime tersambung' : 'Realtime terputus' }}
            </span>
          </div>
          <USeparator
            orientation="vertical"
            class="h-4"
          />
          <span class="text-xs text-dimmed">
            {{ filteredTrips.length }} dari {{ trips.length }} trip aktif
          </span>
          <span
            v-if="lastEventType"
            class="text-xs text-dimmed"
          >
            · pembaruan terakhir {{ lastEventType }} pada {{ formatDateTime(lastEventAt) }}
          </span>
        </div>

        <div class="flex items-center gap-2">
          <USwitch
            v-model="autoRefresh"
            label="Perbarui otomatis"
          />
          <UButton
            color="neutral"
            variant="subtle"
            icon="i-lucide-refresh-cw"
            label="Muat Ulang"
            :loading="pending"
            @click="refresh()"
          />
        </div>
      </div>
    </UCard>

    <ErrorBanner
      v-if="error"
      :message="error.message"
    />

    <div class="grid gap-4 lg:grid-cols-5">
      <div class="lg:col-span-3">
        <TalaudMap
          :polygons="geofence?.polygons ?? []"
          :bbox="geofence?.bbox ?? null"
          :markers="markers"
          :route="routeGeometry"
          :selected-id="selectedTripId"
          max-height-class="max-h-[560px]"
          @select="selectTrip"
        />
      </div>

      <UCard
        class="lg:col-span-2"
        :ui="{ body: 'p-0 sm:p-0 space-y-0' }"
      >
        <template #header>
          <div class="flex flex-col gap-3">
            <div class="flex items-center gap-2">
              <UIcon
                name="i-lucide-activity"
                class="size-4 text-primary"
              />
              <span class="text-sm font-medium text-highlighted">Trip Aktif</span>
            </div>
            <div class="grid gap-2 sm:grid-cols-3">
              <USelect
                v-model="statusFilter"
                :items="statusOptions"
                class="w-full"
              />
              <USelect
                v-model="vehicleFilter"
                :items="vehicleOptions"
                class="w-full"
              />
              <USelect
                v-model="islandFilter"
                :items="islandOptions"
                class="w-full"
              />
            </div>
          </div>
        </template>

        <USkeleton
          v-if="pending && trips.length === 0"
          class="h-24 w-full"
        />

        <ul
          v-else-if="filteredTrips.length > 0"
          class="max-h-[520px] divide-y divide-default overflow-y-auto"
        >
          <li
            v-for="trip in filteredTrips"
            :key="trip.trip_id"
            class="cursor-pointer px-4 py-3 transition-colors"
            :class="trip.trip_id === selectedTripId ? 'bg-elevated/60' : 'hover:bg-elevated/40'"
            @click="selectTrip(trip.trip_id)"
          >
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0">
                <p class="truncate text-sm font-medium text-highlighted">
                  {{ trip.driver_name || 'Driver belum ditugaskan' }}
                </p>
                <p class="truncate text-xs text-dimmed">
                  {{ trip.passenger_name || 'Penumpang' }} · {{ vehicleTypeLabel(trip.vehicle_type) }}
                </p>
              </div>
              <StatusBadge :status="trip.status" />
            </div>
            <div class="mt-2 flex items-center justify-between gap-2 text-xs">
              <CurrencyText :value="trip.fare_idr" />
              <span class="text-dimmed tabular-nums">{{ formatDateTime(trip.updated_at) }}</span>
            </div>
          </li>
        </ul>

        <EmptyState
          v-else
          icon="i-lucide-radio"
          title="Tidak ada trip aktif"
          description="Trip yang sedang berjalan akan muncul di sini secara otomatis."
        />
      </UCard>
    </div>
  </div>
</template>
