<script setup lang="ts">
/**
 * Manajemen voucher: daftar, tambah, ubah, dan hapus kode diskon.
 * Hanya admin yang dapat mengakses halaman ini (middleware `admin-auth`).
 */
import type { Voucher, VoucherPage } from '~/types/api'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Voucher',
  pageDescription: 'Kelola kode voucher diskon untuk penumpang'
})

/** Jumlah baris per halaman. */
const PAGE_SIZE = 20

const api = useApi()
const toast = useToast()
const confirmDialog = useConfirm()

const offset = ref(0)

const { data, pending, error, refresh } = useAsyncData<VoucherPage>(
  'admin-vouchers',
  () => api.listVouchers({ limit: PAGE_SIZE, offset: offset.value }),
  {
    default: () => ({ items: [], total: 0, limit: PAGE_SIZE, offset: 0 }),
    watch: [offset]
  }
)

/** Daftar voucher halaman saat ini. */
const vouchers = computed<Voucher[]>(() => data.value?.items ?? [])

/** Total voucher untuk perhitungan navigasi halaman. */
const total = computed(() => data.value?.total ?? 0)
/** Apakah masih ada halaman berikutnya. */
const hasNext = computed(() => offset.value + PAGE_SIZE < total.value)
/** Apakah bisa mundur satu halaman. */
const hasPrev = computed(() => offset.value > 0)

/** Definisi kolom tabel voucher. */
const columns = [
  { accessorKey: 'code', header: 'Kode' },
  { accessorKey: 'discount', header: 'Diskon' },
  { accessorKey: 'min_fare', header: 'Min. Tarif' },
  { accessorKey: 'quota', header: 'Kuota' },
  { accessorKey: 'period', header: 'Masa Berlaku' },
  { accessorKey: 'active', header: 'Status' },
  { id: 'actions', header: 'Aksi' }
]

const dialogOpen = ref(false)
const selectedVoucher = ref<Voucher | null>(null)

/** Membuka dialog dalam mode tambah. */
function openCreate() {
  selectedVoucher.value = null
  dialogOpen.value = true
}

/** Membuka dialog dalam mode ubah. */
function openEdit(voucher: Voucher) {
  selectedVoucher.value = voucher
  dialogOpen.value = true
}

/** Setelah voucher disimpan, muat ulang halaman agar total & urutan tetap sinkron. */
function handleSaved() {
  refresh()
}

/** Menghapus voucher setelah dikonfirmasi. */
async function remove(voucher: Voucher) {
  const approved = await confirmDialog.confirm({
    title: `Hapus voucher ${voucher.code}?`,
    text: 'Voucher yang dihapus tidak dapat dikembalikan.',
    confirmText: 'Hapus',
    tone: 'error'
  })
  if (!approved) return

  try {
    await api.deleteVoucher(voucher.id)
    if (vouchers.value.length === 1 && offset.value > 0) {
      offset.value = Math.max(0, offset.value - PAGE_SIZE)
    } else {
      await refresh()
    }
    toast.add({
      title: 'Voucher dihapus',
      description: `Kode ${voucher.code} telah dihapus dari daftar voucher.`,
      color: 'success',
      icon: 'i-lucide-circle-check'
    })
  } catch (err) {
    const apiError = toApiRequestError(err)
    toast.add({
      title: 'Gagal menghapus voucher',
      description: errorCodeMessage(apiError.code) ?? apiError.message,
      color: 'error',
      icon: 'i-lucide-triangle-alert'
    })
  }
}

/** Menyusun keterangan kuota pemakaian. */
function quotaLabel(voucher: Voucher): string {
  if (voucher.quota <= 0) return 'Tanpa batas'
  return `${voucher.used_count} / ${voucher.quota}`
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
              name="i-lucide-ticket"
              class="size-4 text-primary"
            />
            <span class="text-sm font-medium text-highlighted">Daftar Voucher</span>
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
              label="Tambah Voucher"
              @click="openCreate"
            />
          </div>
        </div>
      </template>

      <UTable
        :data="vouchers"
        :columns="columns"
        :loading="pending && vouchers.length === 0"
        class="w-full"
      >
        <template #code-cell="{ row }">
          <div class="flex flex-col">
            <span class="font-mono text-sm font-medium text-highlighted">{{ row.original.code }}</span>
            <span
              v-if="row.original.description"
              class="text-xs text-muted"
            >{{ row.original.description }}</span>
          </div>
        </template>

        <template #discount-cell="{ row }">
          <div class="flex items-center gap-2">
            <UBadge
              :color="discountTypeColor(row.original.discount_type)"
              variant="subtle"
            >
              {{ discountTypeLabel(row.original.discount_type) }}
            </UBadge>
            <span class="text-sm tabular-nums text-default">{{ voucherValueLabel(row.original) }}</span>
          </div>
        </template>

        <template #min_fare-cell="{ row }">
          <span class="text-sm tabular-nums text-default">
            {{ row.original.min_fare > 0 ? formatRupiah(row.original.min_fare) : '-' }}
          </span>
        </template>

        <template #quota-cell="{ row }">
          <span class="text-sm tabular-nums text-default">{{ quotaLabel(row.original) }}</span>
        </template>

        <template #period-cell="{ row }">
          <div class="flex flex-col text-xs text-muted">
            <span>Mulai: {{ row.original.starts_at ? formatDateTime(row.original.starts_at) : 'Langsung' }}</span>
            <span>Sampai: {{ row.original.ends_at ? formatDateTime(row.original.ends_at) : 'Tanpa batas' }}</span>
          </div>
        </template>

        <template #active-cell="{ row }">
          <UBadge
            :color="row.original.active ? 'success' : 'neutral'"
            variant="subtle"
          >
            {{ row.original.active ? 'Aktif' : 'Nonaktif' }}
          </UBadge>
        </template>

        <template #actions-cell="{ row }">
          <div class="flex justify-end gap-1">
            <UButton
              color="neutral"
              variant="ghost"
              icon="i-lucide-pencil"
              aria-label="Ubah voucher"
              @click.stop="openEdit(row.original)"
            />
            <UButton
              color="error"
              variant="ghost"
              icon="i-lucide-trash-2"
              aria-label="Hapus voucher"
              @click.stop="remove(row.original)"
            />
          </div>
        </template>

        <template #empty>
          <EmptyState
            icon="i-lucide-ticket"
            title="Belum ada voucher"
            description="Tambahkan kode voucher agar penumpang dapat menikmati potongan tarif."
          />
        </template>
      </UTable>

      <template #footer>
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs text-dimmed tabular-nums">
            Menampilkan {{ vouchers.length }} dari {{ total }} voucher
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

    <VoucherFormDialog
      v-model:open="dialogOpen"
      :voucher="selectedVoucher"
      @saved="handleSaved"
    />
  </div>
</template>
