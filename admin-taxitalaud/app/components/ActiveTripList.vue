<script setup lang="ts">
/**
 * Daftar trip aktif dengan filter status, layanan, dan pulau.
 */
import type { ActiveTripPoint } from '~/types/api'

/**
 * Penanda opsi "semua" pada dropdown filter.
 * reka-ui menolak `value` berupa string kosong, sehingga dipakai penanda
 * khusus yang diperlakukan sebagai "tanpa filter".
 */
const ALL_OPTION = '__semua__'

/** Filter status yang dikendalikan halaman induk. */
const statusFilter = defineModel<string>('statusFilter', { required: true })
/** Filter layanan yang dikendalikan halaman induk. */
const vehicleFilter = defineModel<string>('vehicleFilter', { required: true })
/** Filter pulau yang dikendalikan halaman induk. */
const islandFilter = defineModel<string>('islandFilter', { required: true })

defineProps<{
  /** Trip aktif yang sudah disaring halaman induk. */
  trips: ActiveTripPoint[]
  /** Status pemuatan agar daftar menampilkan indikator. */
  loading?: boolean
  /** ID trip yang sedang dipilih. */
  selectedId?: string | null
  /** Pilihan pulau untuk dropdown filter. */
  islandOptions: { label: string, value: string }[]
}>()

const emit = defineEmits<{
  /** Permintaan memilih trip dari daftar. */
  select: [id: string]
}>()

/** Pilihan status trip aktif. */
const statusOptions: { label: string, value: string }[] = [
  { label: 'Semua status aktif', value: ALL_OPTION },
  { label: 'Driver Ditugaskan', value: 'DRIVER_ASSIGNED' },
  { label: 'Driver Menuju Lokasi', value: 'DRIVER_ARRIVING' },
  { label: 'Dalam Perjalanan', value: 'IN_PROGRESS' }
]

/** Pilihan jenis layanan. */
const vehicleOptions: { label: string, value: string }[] = [
  { label: 'Semua layanan', value: ALL_OPTION },
  { label: 'Taksi', value: 'TAXI' },
  { label: 'Ojek', value: 'OJEK' }
]
</script>

<template>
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
      v-if="loading && trips.length === 0"
      class="h-24 w-full"
    />

    <ul
      v-else-if="trips.length > 0"
      class="max-h-[520px] divide-y divide-default overflow-y-auto"
    >
      <li
        v-for="trip in trips"
        :key="trip.trip_id"
        class="cursor-pointer px-4 py-3 transition-colors"
        :class="trip.trip_id === selectedId ? 'bg-elevated/60' : 'hover:bg-elevated/40'"
        @click="emit('select', trip.trip_id)"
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
</template>
