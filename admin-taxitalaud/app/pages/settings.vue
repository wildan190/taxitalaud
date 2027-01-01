<script setup lang="ts">
/**
 * Pengaturan & status layanan: ringkasan sesi, kesehatan API,
 * koneksi basis data, dan konfigurasi geofence publik.
 */
definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Pengaturan',
  pageDescription: 'Status layanan dan informasi sesi administrator'
})

const api = useApi()
const auth = useAuth()

const { data: health, pending: healthPending, error: healthError, refresh: refreshHealth } = useAsyncData(
  'settings-health',
  () => api.health()
)

const { data: ready, pending: readyPending, error: readyError, refresh: refreshReady } = useAsyncData(
  'settings-ready',
  () => api.ready()
)

const { data: geofence, pending: geofencePending, error: geofenceError, refresh: refreshGeofence } = useAsyncData(
  'settings-geofence',
  () => api.publicGeofence()
)

const refreshing = ref(false)

/** Menyegarkan seluruh status sekaligus. */
async function refreshAll() {
  refreshing.value = true
  try {
    await Promise.all([refreshHealth(), refreshReady(), refreshGeofence()])
  } finally {
    refreshing.value = false
  }
}

/** Warna badge untuk status kesehatan keseluruhan. */
const overallStatus = computed(() => ready.value?.status ?? (readyError.value ? 'error' : 'unknown'))
</script>

<template>
  <div class="space-y-6">
    <UCard>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2">
          <UIcon
            name="i-lucide-activity"
            class="size-4 text-primary"
          />
          <span class="text-sm font-medium text-highlighted">Status Layanan</span>
          <UBadge
            :color="overallStatus === 'ready' ? 'success' : overallStatus === 'degraded' ? 'warning' : 'neutral'"
            variant="subtle"
          >
            {{ overallStatus === 'ready' ? 'Siap' : overallStatus === 'degraded' ? 'Terbatas' : 'Tidak diketahui' }}
          </UBadge>
        </div>
        <UButton
          color="neutral"
          variant="subtle"
          icon="i-lucide-refresh-cw"
          label="Segarkan"
          :loading="refreshing"
          @click="refreshAll"
        />
      </div>
    </UCard>

    <ErrorBanner
      v-if="healthError || readyError || geofenceError"
      :message="(healthError || readyError || geofenceError)?.message || ''"
    />

    <div class="grid gap-4 lg:grid-cols-2">
      <SettingsHealthCard
        :health="health ?? null"
        :loading="healthPending"
      />
      <SettingsDependencyCard
        :ready="ready ?? null"
        :loading="readyPending"
      />
      <SettingsGeofenceCard
        :geofence="geofence ?? null"
        :loading="geofencePending"
      />
      <SettingsSessionCard
        :user="auth.user.value"
        :active-role="auth.activeRole.value"
      />
    </div>
  </div>
</template>
