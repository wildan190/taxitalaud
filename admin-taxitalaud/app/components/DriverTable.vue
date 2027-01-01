<script setup lang="ts">
/**
 * Tabel daftar driver beserta aksi verifikasi dan navigasi halaman.
 */
import type { Driver } from '~/types/api'

defineProps<{
  /** Baris tabel yang ditampilkan. */
  rows: Driver[]
  /** Total data untuk perhitungan navigasi halaman. */
  total: number
  /** Status pemuatan data. */
  loading: boolean
  /** Apakah bisa mundur satu halaman. */
  hasPrev: boolean
  /** Apakah masih ada halaman berikutnya. */
  hasNext: boolean
  /** Jumlah baris per halaman. */
  pageSize: number
}>()

const emit = defineEmits<{
  /** Permintaan memuat ulang data. */
  refresh: []
  /** Permintaan membuka form tambah driver. */
  create: []
  /** Permintaan pindah ke halaman sebelumnya. */
  prev: []
  /** Permintaan pindah ke halaman berikutnya. */
  next: []
  /** Permintaan membuka detail driver. */
  view: [driver: Driver]
  /** Permintaan menyetujui driver. */
  approve: [driver: Driver]
  /** Permintaan menangguhkan driver. */
  suspend: [driver: Driver]
  /** Permintaan membuka dialog verifikasi. */
  verify: [driver: Driver]
}>()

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

/** Ringkasan kendaraan untuk kolom tabel. */
function vehicleSummary(driver: Driver): string {
  const parts = [vehicleTypeLabel(driver.vehicle_type), driver.vehicle_plate]
  const detail = [driver.vehicle_brand, driver.vehicle_color].filter(Boolean).join(' ')
  if (detail) parts.push(detail)
  return parts.filter(Boolean).join(' · ')
}
</script>

<template>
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
            :loading="loading"
            @click="emit('refresh')"
          />
          <UButton
            icon="i-lucide-user-plus"
            label="Tambah Driver"
            @click="emit('create')"
          />
        </div>
      </div>
    </template>

    <UTable
      :data="rows"
      :columns="columns"
      :loading="loading && rows.length === 0"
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
            @click.stop="emit('view', row.original)"
          />
          <UButton
            v-if="row.original.status !== 'APPROVED'"
            color="success"
            variant="ghost"
            icon="i-lucide-circle-check"
            aria-label="Setujui"
            @click.stop="emit('approve', row.original)"
          />
          <UButton
            v-if="row.original.status === 'APPROVED'"
            color="warning"
            variant="ghost"
            icon="i-lucide-shield-off"
            aria-label="Tangguhkan"
            @click.stop="emit('suspend', row.original)"
          />
          <UButton
            color="neutral"
            variant="ghost"
            icon="i-lucide-sliders-horizontal"
            aria-label="Verifikasi dengan catatan"
            @click.stop="emit('verify', row.original)"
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
            @click="emit('prev')"
          />
          <UButton
            color="neutral"
            variant="subtle"
            trailing-icon="i-lucide-chevron-right"
            label="Berikutnya"
            :disabled="!hasNext"
            @click="emit('next')"
          />
        </div>
      </div>
    </template>
  </UCard>
</template>
