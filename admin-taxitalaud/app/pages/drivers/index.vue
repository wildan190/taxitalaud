<script setup lang="ts">
/**
 * Halaman verifikasi driver: filter, ringkasan, tabel, dan aksi verifikasi.
 */
import type { Driver, DriverFilters } from '~/types/api'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Driver',
  pageDescription: 'Verifikasi dokumen dan pantau status driver'
})

/** Jumlah baris per halaman. */
const PAGE_SIZE = 20

const api = useApi()
const toast = useToast()
const confirmDialog = useConfirm()

const filters = ref<DriverFilters>({})
const offset = ref(0)

const { data, pending, error, refresh } = useAsyncData(
  'admin-drivers',
  () => api.listDrivers({ ...filters.value, limit: PAGE_SIZE, offset: offset.value }),
  { watch: [filters, offset] }
)

/** Baris tabel yang ditampilkan. */
const rows = computed(() => data.value?.items ?? [])
/** Total data untuk perhitungan navigasi halaman. */
const total = computed(() => data.value?.total ?? 0)
/** Apakah masih ada halaman berikutnya. */
const hasNext = computed(() => offset.value + PAGE_SIZE < total.value)
/** Apakah bisa mundur satu halaman. */
const hasPrev = computed(() => offset.value > 0)

/** Definisi kolom tabel driver. */
const columns = [
  { accessorKey: 'full_name', header: 'Driver' },
  { accessorKey: 'vehicle_type', header: 'Kendaraan' },
  { accessorKey: 'status', header: 'Status' },
  { accessorKey: 'is_online', header: 'Online' },
  { accessorKey: 'rating', header: 'Rating' },
  { accessorKey: 'total_trips', header: 'Trip' },
  { accessorKey: 'last_location_at', header: 'Lokasi Terakhir' },
  { id: 'actions', header: 'Aksi' }
]

const verifyOpen = ref(false)
const createOpen = ref(false)
const selectedDriver = ref<Driver | null>(null)

/** Menerapkan filter baru lalu kembali ke halaman pertama. */
function applyFilters(value: DriverFilters) {
  filters.value = value
  offset.value = 0
}

/** Menghapus seluruh filter. */
function resetFilters() {
  filters.value = {}
  offset.value = 0
}

/** Membuka dialog verifikasi untuk satu driver. */
function openVerify(driver: Driver) {
  selectedDriver.value = driver
  verifyOpen.value = true
}

/** Menangani aksi ubah status cepat dari tabel. */
async function quickSetStatus(driver: Driver, status: Driver['status']) {
  const approved = await confirmDialog.confirm({
    title: `Ubah status ${driver.full_name}?`,
    text: `Status driver akan diubah menjadi ${driverStatusLabel(status)}.`,
    confirmText: 'Ubah status',
    tone: status === 'APPROVED' ? 'primary' : 'warning'
  })
  if (!approved) return

  try {
    await api.verifyDriver(driver.user_id, { status })
    toast.add({
      title: 'Status diperbarui',
      description: `${driver.full_name} berstatus ${driverStatusLabel(status)}.`,
      color: 'success',
      icon: 'i-lucide-circle-check'
    })
    await refresh()
  } catch (apiError) {
    const parsed = toApiRequestError(apiError)
    toast.add({
      title: 'Gagal memperbarui status',
      description: errorCodeMessage(parsed.code) ?? parsed.message,
      color: 'error',
      icon: 'i-lucide-triangle-alert'
    })
  }
}

/** Setelah akun driver baru dibuat, fokuskan daftar ke driver menunggu verifikasi. */
function handleCreated() {
  offset.value = 0
  filters.value = { status: 'PENDING' }
  refresh()
}

/** Ringkasan kendaraan untuk kolom tabel. */
function vehicleSummary(driver: Driver): string {
  const parts = [vehicleTypeLabel(driver.vehicle_type), driver.vehicle_plate]
  const detail = [driver.vehicle_brand, driver.vehicle_color].filter(Boolean).join(' ')
  if (detail) parts.push(detail)
  return parts.filter(Boolean).join(' · ')
}

/** Buka halaman detail driver. */
function openDetail(driver: Driver) {
  return navigateTo(`/drivers/${driver.user_id}`)
}
</script>

<template>
  <div class="space-y-6">
    <DriverSummaryCards :summary="data?.summary" />

    <DriverFilters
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
              name="i-lucide-id-card"
              class="size-4 text-primary"
            />
            <span class="text-sm font-medium text-highlighted">Daftar Driver</span>
            <UBadge
              color="neutral"
              variant="subtle"
            >
              {{ total }}
            </UBadge>
          </div>
          <div class="flex items-center gap-2">
            <UButton
              color="neutral"
              variant="subtle"
              icon="i-lucide-refresh-cw"
              aria-label="Muat ulang"
              :loading="pending"
              @click="refresh()"
            />
            <UButton
              icon="i-lucide-user-plus"
              label="Tambah Driver"
              @click="createOpen = true"
            />
          </div>
        </div>
      </template>

      <UTable
        :data="rows"
        :columns="columns"
        :loading="pending && rows.length === 0"
        class="w-full"
      >
        <template #full_name-cell="{ row }">
          <div class="flex items-center gap-2">
            <UAvatar
              :alt="row.original.full_name"
              size="xs"
            />
            <div class="min-w-0">
              <p class="truncate text-sm font-medium text-highlighted">
                {{ row.original.full_name }}
              </p>
              <p class="truncate text-xs text-dimmed">
                {{ row.original.phone || '-' }}
              </p>
            </div>
          </div>
        </template>

        <template #vehicle_type-cell="{ row }">
          <span class="text-sm text-default">{{ vehicleSummary(row.original) }}</span>
        </template>

        <template #status-cell="{ row }">
          <StatusBadge
            :status="row.original.status"
            type="driver"
          />
        </template>

        <template #is_online-cell="{ row }">
          <UBadge
            :color="row.original.is_online ? 'success' : 'neutral'"
            variant="subtle"
          >
            {{ row.original.is_online ? 'Online' : 'Offline' }}
          </UBadge>
        </template>

        <template #rating-cell="{ row }">
          <div class="flex items-center gap-1 text-sm tabular-nums text-default">
            <UIcon
              v-if="row.original.rating"
              name="i-lucide-star"
              class="size-3.5 text-warning"
            />
            <span>{{ row.original.rating ? row.original.rating.toFixed(1) : '-' }}</span>
            <span
              v-if="row.original.rating_count"
              class="text-xs text-dimmed"
            >
              ({{ row.original.rating_count }})
            </span>
          </div>
        </template>

        <template #total_trips-cell="{ row }">
          <span class="text-sm tabular-nums text-default">{{ row.original.total_trips ?? 0 }}</span>
        </template>

        <template #last_location_at-cell="{ row }">
          <div class="text-xs">
            <p class="text-default">
              {{ formatDateTime(row.original.last_location_at) }}
            </p>
            <p class="text-dimmed tabular-nums">
              {{ formatCoordinate(row.original.last_point?.lat, row.original.last_point?.lng) }}
            </p>
          </div>
        </template>

        <template #actions-cell="{ row }">
          <div class="flex justify-end gap-1">
            <UButton
              color="neutral"
              variant="ghost"
              icon="i-lucide-eye"
              aria-label="Lihat detail"
              @click.stop="openDetail(row.original)"
            />
            <UButton
              v-if="row.original.status !== 'APPROVED'"
              color="success"
              variant="ghost"
              icon="i-lucide-circle-check"
              aria-label="Setujui"
              @click.stop="quickSetStatus(row.original, 'APPROVED')"
            />
            <UButton
              v-if="row.original.status === 'APPROVED'"
              color="warning"
              variant="ghost"
              icon="i-lucide-shield-off"
              aria-label="Tangguhkan"
              @click.stop="quickSetStatus(row.original, 'SUSPENDED')"
            />
            <UButton
              color="neutral"
              variant="ghost"
              icon="i-lucide-sliders-horizontal"
              aria-label="Verifikasi dengan catatan"
              @click.stop="openVerify(row.original)"
            />
          </div>
        </template>

        <template #empty>
          <EmptyState
            icon="i-lucide-id-card"
            title="Tidak ada driver"
            description="Ubah filter atau tambahkan akun driver baru."
          />
        </template>
      </UTable>

      <template #footer>
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs text-dimmed tabular-nums">
            Menampilkan {{ rows.length }} dari {{ total }} driver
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

    <DriverVerifyDialog
      v-model:open="verifyOpen"
      :driver="selectedDriver"
      @verified="refresh()"
    />

    <DriverFormDialog
      v-model:open="createOpen"
      @created="handleCreated"
    />
  </div>
</template>
