<script setup lang="ts">
// Dashboard KPI operasional.
definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Dashboard',
  pageDescription: 'Ringkasan operasional hari ini'
})

const api = useApi()

const { data, pending, error, refresh } = useAsyncData(
  'admin-stats',
  () => api.getStats()
)

/** Nilai KPI yang sudah diformat untuk ditampilkan. */
const kpis = computed(() => {
  const stats = data.value
  return [
    {
      title: 'Trip Hari Ini',
      value: String(stats?.trips_today ?? 0),
      icon: 'i-lucide-route',
      color: 'primary' as const
    },
    {
      title: 'Trip Aktif',
      value: String(stats?.active_trips ?? 0),
      icon: 'i-lucide-activity',
      color: 'info' as const
    },
    {
      title: 'Driver Online',
      value: String(stats?.drivers_online ?? 0),
      icon: 'i-lucide-car-taxi-front',
      color: 'success' as const
    },
    {
      title: 'Selesai Hari Ini',
      value: String(stats?.completed_today ?? 0),
      icon: 'i-lucide-circle-check',
      color: 'success' as const
    },
    {
      title: 'Dibatalkan',
      value: String(stats?.cancelled_today ?? 0),
      icon: 'i-lucide-circle-x',
      color: 'error' as const
    },
    {
      title: 'Tingkat Penyelesaian',
      value: formatPercent(stats?.completion_rate ?? 0, 1),
      icon: 'i-lucide-percent',
      color: 'warning' as const
    },
    {
      title: 'Pendapatan Hari Ini',
      value: formatRupiah(stats?.revenue_today_idr ?? 0),
      icon: 'i-lucide-banknote',
      color: 'primary' as const
    }
  ]
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <p class="text-sm text-muted">
        Data diperbarui secara manual. Tekan "Muat Ulang" untuk memperbarui.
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

    <ErrorBanner
      v-if="error"
      :message="error.message"
    />

    <USkeleton
      v-if="pending && !data"
      class="h-24 w-full"
    />

    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <KpiCard
        v-for="kpi in kpis"
        :key="kpi.title"
        :title="kpi.title"
        :value="kpi.value"
        :icon="kpi.icon"
        :color="kpi.color"
      />
    </div>

    <UCard>
      <template #header>
        <div class="flex items-center gap-2">
          <UIcon
            name="i-lucide-info"
            class="size-4 text-muted"
          />
          <span class="text-sm font-medium text-highlighted">Pintasan</span>
        </div>
      </template>
      <div class="flex flex-wrap gap-2">
        <UButton
          to="/drivers"
          color="neutral"
          variant="subtle"
          icon="i-lucide-id-card"
          label="Verifikasi Driver"
        />
        <UButton
          to="/monitoring"
          color="neutral"
          variant="subtle"
          icon="i-lucide-activity"
          label="Monitoring Trip"
        />
        <UButton
          to="/pricing"
          color="neutral"
          variant="subtle"
          icon="i-lucide-tags"
          label="Atur Tarif"
        />
        <UButton
          to="/settings"
          color="neutral"
          variant="subtle"
          icon="i-lucide-settings"
          label="Status Layanan"
        />
      </div>
    </UCard>
  </div>
</template>
