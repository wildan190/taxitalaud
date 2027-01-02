<script setup lang="ts">
/**
 * Riwayat top-up saldo dompet: daftar transaksi penumpang dengan paginasi.
 * Hanya admin yang dapat mengakses halaman ini (middleware `admin-auth`).
 */
import type { TopUp, TopUpPage } from '~/types/api'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Top-up Saldo',
  pageDescription: 'Riwayat top-up saldo dompet penumpang'
})

/** Jumlah baris per halaman. */
const PAGE_SIZE = 20

const api = useApi()

const offset = ref(0)

const { data, pending, error, refresh } = useAsyncData<TopUpPage>(
  'admin-topups',
  () => api.listTopUps({ limit: PAGE_SIZE, offset: offset.value }),
  {
    default: () => ({ items: [], total: 0, limit: PAGE_SIZE, offset: 0 }),
    watch: [offset]
  }
)

/** Daftar top-up halaman saat ini. */
const topUps = computed<TopUp[]>(() => data.value?.items ?? [])

/** Total top-up untuk perhitungan navigasi halaman. */
const total = computed(() => data.value?.total ?? 0)
/** Apakah masih ada halaman berikutnya. */
const hasNext = computed(() => offset.value + PAGE_SIZE < total.value)
/** Apakah bisa mundur satu halaman. */
const hasPrev = computed(() => offset.value > 0)

/** Definisi kolom tabel top-up. */
const columns = [
  { accessorKey: 'user_name', header: 'Penumpang' },
  { accessorKey: 'order_id', header: 'ID Pesanan' },
  { accessorKey: 'gross_amount_idr', header: 'Nominal' },
  { accessorKey: 'status', header: 'Status' },
  { accessorKey: 'payment_type', header: 'Metode' },
  { accessorKey: 'created_at', header: 'Tanggal' }
]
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
              name="i-lucide-wallet"
              class="size-4 text-primary"
            />
            <span class="text-sm font-medium text-highlighted">Riwayat Top-up Saldo</span>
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
            aria-label="Muat ulang"
            :loading="pending"
            @click="refresh()"
          />
        </div>
      </template>

      <UTable
        :data="topUps"
        :columns="columns"
        :loading="pending && topUps.length === 0"
        class="w-full"
      >
        <template #user_name-cell="{ row }">
          <span class="text-sm text-default">{{ row.original.user_name || '-' }}</span>
        </template>

        <template #order_id-cell="{ row }">
          <span class="font-mono text-xs text-muted">{{ row.original.order_id }}</span>
        </template>

        <template #gross_amount_idr-cell="{ row }">
          <span class="text-sm font-medium tabular-nums text-highlighted">
            {{ formatRupiah(row.original.gross_amount_idr) }}
          </span>
        </template>

        <template #status-cell="{ row }">
          <UBadge
            :color="topUpStatusColor(row.original.status)"
            variant="subtle"
          >
            {{ topUpStatusLabel(row.original.status) }}
          </UBadge>
        </template>

        <template #payment_type-cell="{ row }">
          <span class="text-sm text-default">{{ row.original.payment_type || '-' }}</span>
        </template>

        <template #created_at-cell="{ row }">
          <span class="text-xs text-default tabular-nums">
            {{ formatDateTime(row.original.created_at) }}
          </span>
        </template>

        <template #empty>
          <EmptyState
            icon="i-lucide-wallet"
            title="Belum ada top-up"
            description="Transaksi top-up saldo dompet penumpang akan muncul di sini."
          />
        </template>
      </UTable>

      <template #footer>
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs text-dimmed tabular-nums">
            Menampilkan {{ topUps.length }} dari {{ total }} top-up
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
  </div>
</template>
