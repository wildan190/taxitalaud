<script setup lang="ts">
/**
 * Ringkasan agregat driver untuk halaman verifikasi.
 */
import type { DriverSummary } from '~/types/api'

const props = defineProps<{
  /** Agregat dari `GET /api/v1/admin/drivers`. */
  summary?: DriverSummary | null
}>()

/** Daftar kartu ringkasan yang ditampilkan. */
const cards = computed(() => [
  { title: 'Total Driver', value: props.summary?.total ?? 0, icon: 'i-lucide-users', color: 'primary' as const },
  { title: 'Menunggu Verifikasi', value: props.summary?.pending ?? 0, icon: 'i-lucide-clock', color: 'warning' as const },
  { title: 'Disetujui', value: props.summary?.approved ?? 0, icon: 'i-lucide-circle-check', color: 'success' as const },
  { title: 'Ditolak', value: props.summary?.rejected ?? 0, icon: 'i-lucide-circle-x', color: 'error' as const },
  { title: 'Sedang Online', value: props.summary?.online ?? 0, icon: 'i-lucide-wifi', color: 'info' as const }
])
</script>

<template>
  <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
    <KpiCard
      v-for="card in cards"
      :key="card.title"
      :title="card.title"
      :value="String(card.value)"
      :icon="card.icon"
      :color="card.color"
    />
  </div>
</template>
