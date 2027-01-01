<script setup lang="ts">
/**
 * Pengaturan tarif per jenis layanan (Taksi & Ojek).
 * Setiap kartu menyimpan perubahan secara terpisah.
 */
import type { Pricing } from '~/types/api'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Tarif',
  pageDescription: 'Atur tarif dasar, jarak, waktu, dan pengali tarif'
})

const api = useApi()

const { data, pending, error, refresh } = useAsyncData(
  'admin-pricing',
  () => api.getPricing(),
  { default: () => ({ items: [] }) }
)

/** Daftar tarif, diurutkan agar Taksi selalu tampil sebelum Ojek. */
const pricingList = computed<Pricing[]>(() => {
  const order: Record<string, number> = { TAXI: 0, OJEK: 1 }
  return [...(data.value?.items ?? [])].sort((a, b) => (order[a.vehicle_type] ?? 99) - (order[b.vehicle_type] ?? 99))
})

/** Mengganti data satu kartu setelah tersimpan tanpa memuat ulang seluruh daftar. */
function handleSaved(updated: Pricing) {
  const items = data.value?.items ?? []
  const index = items.findIndex(item => item.id === updated.id)
  if (index >= 0) {
    items.splice(index, 1, updated)
  }
}
</script>

<template>
  <div class="space-y-6">
    <UCard>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <p class="text-sm text-muted">
          Perubahan tarif berlaku untuk estimasi dan pemesanan baru.
        </p>
        <UButton
          color="neutral"
          variant="subtle"
          icon="i-lucide-refresh-cw"
          label="Muat Ulang"
          :loading="pending"
          @click="refresh()"
        />
      </div>
    </UCard>

    <ErrorBanner
      v-if="error"
      :message="error.message"
    />

    <USkeleton
      v-if="pending && pricingList.length === 0"
      class="h-64 w-full"
    />

    <div
      v-else-if="pricingList.length > 0"
      class="grid gap-4 xl:grid-cols-2"
    >
      <PricingCard
        v-for="pricing in pricingList"
        :key="pricing.id"
        :pricing="pricing"
        @saved="handleSaved"
      />
    </div>

    <UCard v-else>
      <EmptyState
        icon="i-lucide-tags"
        title="Belum ada konfigurasi tarif"
        description="Hubungi tim teknis untuk menyiapkan tarif layanan Taksi dan Ojek."
      />
    </UCard>
  </div>
</template>
