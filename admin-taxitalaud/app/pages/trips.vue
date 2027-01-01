<script setup lang="ts">
/**
 * Riwayat trip dengan filter status, layanan, dan rentang tanggal.
 */
import type { Trip, TripFilters } from '~/types/api'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Riwayat Trip',
  pageDescription: 'Telusuri seluruh perjalanan beserta rincian tarif'
})

/** Jumlah baris per halaman. */
const PAGE_SIZE = 25
const api = useApi()

const filters = ref<TripFilters>({})
const offset = ref(0)

const { data, pending, error, refresh } = useAsyncData(
  'admin-trips',
  () => api.listTrips({ ...filters.value, limit: PAGE_SIZE, offset: offset.value }),
  { watch: [filters, offset], default: () => ({ items: [], total: 0, limit: PAGE_SIZE, offset: 0 }) }
)

/** Baris tabel. */
const rows = computed<Trip[]>(() => data.value?.items ?? [])
/** Total data untuk navigasi halaman. */
const total = computed(() => data.value?.total ?? 0)
/** Apakah masih ada halaman berikutnya. */
const hasNext = computed(() => offset.value + PAGE_SIZE < total.value)
/** Apakah bisa mundur satu halaman. */
const hasPrev = computed(() => offset.value > 0)

/** Definisi kolom tabel trip. */
const columns = [
  { accessorKey: 'requested_at', header: 'Waktu' },
  { accessorKey: 'passenger_name', header: 'Penumpang' },
  { accessorKey: 'driver_name', header: 'Driver' },
  { accessorKey: 'pickup', header: 'Rute' },
  { accessorKey: 'distance_km', header: 'Jarak' },
  { accessorKey: 'fare_idr', header: 'Tarif' },
  { accessorKey: 'payment_method', header: 'Bayar' },
  { accessorKey: 'status', header: 'Status' },
  { id: 'actions', header: 'Aksi' }
]

const detailOpen = ref(false)
const selectedTrip = ref<Trip | null>(null)

/** Menerapkan filter lalu kembali ke halaman pertama. */
function applyFilters(value: TripFilters) {
  filters.value = value
  offset.value = 0
}

/** Mengosongkan seluruh filter lalu kembali ke halaman pertama. */
function resetFilters() {
  filters.value = {}
  offset.value = 0
}

/** Membuka rincian trip. */
function openDetail(trip: Trip) {
  selectedTrip.value = trip
  detailOpen.value = true
}
</script>

<template>
  <div class="space-y-6">
    <TripFilters
      :model-value="filters"
      :loading="pending"
      @apply="applyFilters"
      @reset="resetFilters"
    />

    <ErrorBanner
      v-if="error"
      :message="error.message"
    />

    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <template #header>
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <UIcon
              name="i-lucide-route"
              class="size-4 text-primary"
            />
            <span class="text-sm font-medium text-highlighted">Riwayat Trip</span>
            <UBadge
              color="neutral"
              variant="subtle"
            >
              {{ total }}
            </UBadge>
          </div>
          <UButton
            color="neutral"
            variant="subtle"
            icon="i-lucide-refresh-cw"
            label="Muat Ulang"
            :loading="pending"
            @click="refresh()"
          />
        </div>
      </template>

      <UTable
        :data="rows"
        :columns="columns"
        :loading="pending && rows.length === 0"
        class="w-full"
      >
        <template #requested_at-cell="{ row }">
          <span class="text-xs text-default tabular-nums">
            {{ formatDateTime(row.original.requested_at) }}
          </span>
        </template>

        <template #passenger_name-cell="{ row }">
          <span class="text-sm text-default">{{ row.original.passenger_name || '-' }}</span>
        </template>

        <template #driver_name-cell="{ row }">
          <div class="text-sm">
            <p class="text-default">
              {{ row.original.driver_name || 'Belum ditugaskan' }}
            </p>
            <p
              v-if="row.original.driver_plate"
              class="text-xs text-dimmed"
            >
              {{ row.original.driver_plate }}
            </p>
          </div>
        </template>

        <template #pickup-cell="{ row }">
          <div class="max-w-[220px] text-xs">
            <p class="truncate text-default">
              {{ row.original.pickup_address || formatCoordinate(row.original.pickup?.lat, row.original.pickup?.lng) }}
            </p>
            <p class="truncate text-dimmed">
              → {{ row.original.dropoff_address || formatCoordinate(row.original.dropoff?.lat, row.original.dropoff?.lng) }}
            </p>
          </div>
        </template>

        <template #distance_km-cell="{ row }">
          <span class="text-sm tabular-nums text-default">
            {{ row.original.distance_km ? `${row.original.distance_km.toFixed(2)} km` : '-' }}
          </span>
        </template>

        <template #fare_idr-cell="{ row }">
          <CurrencyText :value="row.original.fare_idr" />
        </template>

        <template #payment_method-cell="{ row }">
          <span class="flex items-center gap-1 text-sm text-default">
            <UIcon
              :name="paymentMethodIcon(row.original.payment_method)"
              class="size-4 text-muted"
            />
            {{ paymentMethodLabel(row.original.payment_method) }}
          </span>
        </template>

        <template #status-cell="{ row }">
          <StatusBadge :status="row.original.status" />
        </template>

        <template #actions-cell="{ row }">
          <div class="flex justify-end">
            <UButton
              color="neutral"
              variant="ghost"
              icon="i-lucide-eye"
              aria-label="Lihat rincian"
              @click.stop="openDetail(row.original)"
            />
          </div>
        </template>

        <template #empty>
          <EmptyState
            icon="i-lucide-route"
            title="Belum ada trip"
            description="Sesuaikan filter untuk melihat riwayat perjalanan."
          />
        </template>
      </UTable>

      <template #footer>
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs text-dimmed tabular-nums">
            Menampilkan {{ rows.length }} dari {{ total }} trip
          </p>
          <div class="flex gap-2">
            <UButton
              color="neutral"
              variant="subtle"
              icon="i-lucide-chevron-left"
              label="Sebelumnya"
              :disabled="!hasPrev"
              @click="offset = Math.max(0, offset - PAGE_SIZE)"
            />
            <UButton
              color="neutral"
              variant="subtle"
              trailing-icon="i-lucide-chevron-right"
              label="Berikutnya"
              :disabled="!hasNext"
              @click="offset += PAGE_SIZE"
            />
          </div>
        </div>
      </template>
    </UCard>

    <TripDetailDialog
      v-model:open="detailOpen"
      :trip="selectedTrip"
    />
  </div>
</template>
