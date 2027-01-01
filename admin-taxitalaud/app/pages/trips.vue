<script setup lang="ts">
/**
 * Riwayat trip dengan filter status, layanan, dan rentang tanggal.
 */
import type { Trip, TripFilters, TripStatus, VehicleType } from '~/types/api'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Riwayat Trip',
  pageDescription: 'Telusuri seluruh perjalanan beserta rincian tarif'
})

/** Jumlah baris per halaman. */
const PAGE_SIZE = 25
/** Offset zona waktu WITA (Kepulauan Talaud). */
const TALAUD_UTC_OFFSET = '+08:00'

/**
 * Penanda opsi "semua" pada dropdown filter.
 * reka-ui menolak `value` berupa string kosong, sehingga dipakai penanda
 * khusus yang dikonversi menjadi `undefined` saat dikirim ke API.
 */
const ALL_OPTION = '__semua__'

/** Nilai filter status: salah satu status trip atau penanda "semua". */
type StatusFilter = TripStatus | typeof ALL_OPTION
/** Nilai filter layanan: salah satu jenis layanan atau penanda "semua". */
type VehicleFilter = VehicleType | typeof ALL_OPTION

const api = useApi()

/** Rentang tanggal tersimpan dalam format `YYYY-MM-DD` dari input. */
const form = reactive({
  status: ALL_OPTION as StatusFilter,
  vehicle_type: ALL_OPTION as VehicleFilter,
  from: '',
  to: ''
})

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

/** Pilihan status trip. */
const statusOptions: { label: string, value: StatusFilter }[] = [
  { label: 'Semua status', value: ALL_OPTION },
  { label: 'Diminta', value: 'REQUESTED' },
  { label: 'Driver Ditugaskan', value: 'DRIVER_ASSIGNED' },
  { label: 'Driver Menuju Lokasi', value: 'DRIVER_ARRIVING' },
  { label: 'Dalam Perjalanan', value: 'IN_PROGRESS' },
  { label: 'Selesai', value: 'COMPLETED' },
  { label: 'Dibatalkan', value: 'CANCELLED' }
]

/** Pilihan jenis layanan. */
const vehicleOptions: { label: string, value: VehicleFilter }[] = [
  { label: 'Semua layanan', value: ALL_OPTION },
  { label: 'Taksi', value: 'TAXI' },
  { label: 'Ojek', value: 'OJEK' }
]

const detailOpen = ref(false)
const selectedTrip = ref<Trip | null>(null)

/** Mengubah tanggal lokal menjadi stempel waktu RFC3339 pada zona WITA. */
function toRfc3339(date: string, endOfDay: boolean): string | undefined {
  if (!date) return undefined
  return `${date}T${endOfDay ? '23:59:59' : '00:00:00'}${TALAUD_UTC_OFFSET}`
}

/** Menerapkan filter lalu kembali ke halaman pertama. */
function apply() {
  filters.value = {
    status: form.status === ALL_OPTION ? undefined : form.status,
    vehicle_type: form.vehicle_type === ALL_OPTION ? undefined : form.vehicle_type,
    from: toRfc3339(form.from, false),
    to: toRfc3339(form.to, true)
  }
  offset.value = 0
}

/** Mengosongkan seluruh filter. */
function reset() {
  form.status = ALL_OPTION
  form.vehicle_type = ALL_OPTION
  form.from = ''
  form.to = ''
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
    <UCard>
      <UForm
        :state="form"
        class="grid gap-3 md:grid-cols-12"
        @submit="apply"
      >
        <UFormField
          label="Status"
          class="md:col-span-3"
        >
          <USelect
            v-model="form.status"
            :items="statusOptions"
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="Layanan"
          class="md:col-span-2"
        >
          <USelect
            v-model="form.vehicle_type"
            :items="vehicleOptions"
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="Dari tanggal"
          class="md:col-span-2"
        >
          <UInput
            v-model="form.from"
            type="date"
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="Sampai tanggal"
          class="md:col-span-2"
        >
          <UInput
            v-model="form.to"
            type="date"
            class="w-full"
          />
        </UFormField>

        <div class="flex items-end gap-2 md:col-span-3">
          <UButton
            type="submit"
            icon="i-lucide-filter"
            label="Terapkan"
            :loading="pending"
            class="flex-1 justify-center"
          />
          <UButton
            color="neutral"
            variant="subtle"
            icon="i-lucide-rotate-ccw"
            aria-label="Reset filter"
            @click="reset"
          />
        </div>
      </UForm>
    </UCard>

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
