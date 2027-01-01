<script setup lang="ts">
/**
 * Manajemen titik penting (POI): daftar, tambah, ubah, hapus, dan pratinjau peta.
 */
import type { Poi, PoiPage } from '~/types/api'
import type { MapMarker } from '~/utils/map'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'POI',
  pageDescription: 'Kelola titik penting seperti pelabuhan, pasar, dan bandara'
})

/** Jumlah baris per halaman. */
const PAGE_SIZE = 20

const api = useApi()
const toast = useToast()
const confirmDialog = useConfirm()

const offset = ref(0)

const { data, pending, error, refresh } = useAsyncData<PoiPage>(
  'admin-pois',
  () => api.listPois({ limit: PAGE_SIZE, offset: offset.value }),
  {
    default: () => ({ items: [], total: 0, limit: PAGE_SIZE, offset: 0 }),
    watch: [offset]
  }
)

/** Daftar POI halaman saat ini, terurut berdasarkan nama. */
const pois = computed<Poi[]>(() => {
  return [...(data.value?.items ?? [])].sort((a, b) => a.name.localeCompare(b.name, 'id'))
})

/** Total POI untuk perhitungan navigasi halaman. */
const total = computed(() => data.value?.total ?? 0)
/** Apakah masih ada halaman berikutnya. */
const hasNext = computed(() => offset.value + PAGE_SIZE < total.value)
/** Apakah bisa mundur satu halaman. */
const hasPrev = computed(() => offset.value > 0)

/** Definisi kolom tabel POI. */
const columns = [
  { accessorKey: 'name', header: 'Nama' },
  { accessorKey: 'category', header: 'Kategori' },
  { accessorKey: 'island', header: 'Pulau' },
  { accessorKey: 'address', header: 'Alamat' },
  { accessorKey: 'coordinate', header: 'Koordinat' },
  { id: 'actions', header: 'Aksi' }
]

/** Penanda peta untuk seluruh POI. */
const markers = computed<MapMarker[]>(() =>
  pois.value
    .filter(poi => Number.isFinite(poi.lat) && Number.isFinite(poi.lng))
    .map(poi => ({
      id: poi.id,
      lat: poi.lat,
      lng: poi.lng,
      label: `${poi.name} · ${poiCategoryLabel(poi.category)}`,
      tone: 'primary' as const
    }))
)

const dialogOpen = ref(false)
const selectedPoi = ref<Poi | null>(null)

/** Membuka dialog dalam mode tambah. */
function openCreate() {
  selectedPoi.value = null
  dialogOpen.value = true
}

/** Membuka dialog dalam mode ubah. */
function openEdit(poi: Poi) {
  selectedPoi.value = poi
  dialogOpen.value = true
}

/** Setelah POI disimpan, muat ulang halaman agar total & urutan tetap sinkron. */
function handleSaved() {
  refresh()
}

/** Menghapus POI setelah dikonfirmasi. */
async function remove(poi: Poi) {
  const approved = await confirmDialog.confirm({
    title: `Hapus ${poi.name}?`,
    text: 'Titik penting yang dihapus tidak dapat dikembalikan.',
    confirmText: 'Hapus',
    tone: 'error'
  })
  if (!approved) return

  try {
    await api.deletePoi(poi.id)
    // Bila baris terakhir halaman ini terhapus, mundur satu halaman; jika tidak,
    // cukup muat ulang agar total dan isi halaman tetap sinkron.
    if (pois.value.length === 1 && offset.value > 0) {
      offset.value = Math.max(0, offset.value - PAGE_SIZE)
    } else {
      await refresh()
    }
    toast.add({
      title: 'POI dihapus',
      description: `${poi.name} telah dihapus dari data titik penting.`,
      color: 'success',
      icon: 'i-lucide-circle-check'
    })
  } catch (err) {
    const apiError = toApiRequestError(err)
    toast.add({
      title: 'Gagal menghapus POI',
      description: errorCodeMessage(apiError.code) ?? apiError.message,
      color: 'error',
      icon: 'i-lucide-triangle-alert'
    })
  }
}
</script>

<template>
  <div class="space-y-6">
    <ErrorBanner
      v-if="error"
      :message="error.message"
    />

    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <template #header>
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <UIcon
              name="i-lucide-map-pin"
              class="size-4 text-primary"
            />
            <span class="text-sm font-medium text-highlighted">Daftar POI</span>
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
              icon="i-lucide-plus"
              label="Tambah POI"
              @click="openCreate"
            />
          </div>
        </div>
      </template>

      <UTable
        :data="pois"
        :columns="columns"
        :loading="pending && pois.length === 0"
        class="w-full"
      >
        <template #name-cell="{ row }">
          <span class="text-sm font-medium text-highlighted">{{ row.original.name }}</span>
        </template>

        <template #category-cell="{ row }">
          <UBadge
            :color="poiCategoryColor(row.original.category)"
            variant="subtle"
          >
            {{ poiCategoryLabel(row.original.category) }}
          </UBadge>
        </template>

        <template #island-cell="{ row }">
          <span class="text-sm text-default">{{ row.original.island || '-' }}</span>
        </template>

        <template #address-cell="{ row }">
          <span class="block max-w-[320px] truncate text-sm text-muted">
            {{ row.original.address || '-' }}
          </span>
        </template>

        <template #coordinate-cell="{ row }">
          <span class="text-sm tabular-nums text-default">
            {{ formatCoordinate(row.original.lat, row.original.lng) }}
          </span>
        </template>

        <template #actions-cell="{ row }">
          <div class="flex justify-end gap-1">
            <UButton
              color="neutral"
              variant="ghost"
              icon="i-lucide-pencil"
              aria-label="Ubah POI"
              @click.stop="openEdit(row.original)"
            />
            <UButton
              color="error"
              variant="ghost"
              icon="i-lucide-trash-2"
              aria-label="Hapus POI"
              @click.stop="remove(row.original)"
            />
          </div>
        </template>

        <template #empty>
          <EmptyState
            icon="i-lucide-map-pin"
            title="Belum ada POI"
            description="Tambahkan titik penting untuk memudahkan penumpang."
          />
        </template>
      </UTable>

      <template #footer>
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs text-dimmed tabular-nums">
            Menampilkan {{ pois.length }} dari {{ total }} POI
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

    <TalaudMap :markers="markers" />

    <PoiFormDialog
      v-model:open="dialogOpen"
      :poi="selectedPoi"
      @saved="handleSaved"
    />
  </div>
</template>
