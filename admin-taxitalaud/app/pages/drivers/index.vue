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

    <DriverTable
      :rows="rows"
      :total="total"
      :loading="pending"
      :has-prev="hasPrev"
      :has-next="hasNext"
      :page-size="PAGE_SIZE"
      @refresh="refresh()"
      @create="createOpen = true"
      @prev="offset = Math.max(0, offset - PAGE_SIZE)"
      @next="offset += PAGE_SIZE"
      @view="openDetail"
      @approve="d => quickSetStatus(d, 'APPROVED')"
      @suspend="d => quickSetStatus(d, 'SUSPENDED')"
      @verify="openVerify"
    />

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
