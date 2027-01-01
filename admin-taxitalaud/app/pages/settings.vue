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

/** Warna badge untuk hasil pemeriksaan komponen. */
function checkColor(value?: string): 'success' | 'error' | 'neutral' {
  if (value === 'ok') return 'success'
  if (value === 'error') return 'error'
  return 'neutral'
}

/** Jumlah titik pada seluruh polygon geofence. */
const geofencePointCount = computed(() =>
  (geofence.value?.polygons ?? []).reduce((sum, ring) => sum + ring.length, 0)
)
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
      <UCard :ui="{ body: 'space-y-3' }">
        <template #header>
          <div class="flex items-center gap-2">
            <UIcon
              name="i-lucide-server"
              class="size-4 text-primary"
            />
            <span class="text-sm font-medium text-highlighted">Kesehatan API</span>
          </div>
        </template>

        <USkeleton
          v-if="healthPending && !health"
          class="h-24"
        />

        <dl
          v-else
          class="space-y-2 text-sm"
        >
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Aplikasi
            </dt>
            <dd class="text-default">
              {{ health?.app || '-' }}
            </dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Versi
            </dt>
            <dd class="text-default">
              {{ health?.version || '-' }}
            </dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Lingkungan
            </dt>
            <dd class="text-default">
              {{ health?.env || '-' }}
            </dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Status
            </dt>
            <dd>
              <UBadge
                :color="health?.status === 'ok' ? 'success' : 'neutral'"
                variant="subtle"
              >
                {{ health?.status || '-' }}
              </UBadge>
            </dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Waktu server
            </dt>
            <dd class="text-default">
              {{ formatDateTime(health?.time) }}
            </dd>
          </div>
        </dl>
      </UCard>

      <UCard :ui="{ body: 'space-y-3' }">
        <template #header>
          <div class="flex items-center gap-2">
            <UIcon
              name="i-lucide-database"
              class="size-4 text-primary"
            />
            <span class="text-sm font-medium text-highlighted">Ketergantungan</span>
          </div>
        </template>

        <USkeleton
          v-if="readyPending && !ready"
          class="h-24"
        />

        <dl
          v-else
          class="space-y-2 text-sm"
        >
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              PostgreSQL
            </dt>
            <dd>
              <UBadge
                :color="checkColor(ready?.checks?.postgres)"
                variant="subtle"
              >
                {{ ready?.checks?.postgres === 'ok' ? 'Normal' : ready?.checks?.postgres === 'error' ? 'Gangguan' : 'Tidak diketahui' }}
              </UBadge>
            </dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Redis
            </dt>
            <dd>
              <UBadge
                :color="checkColor(ready?.checks?.redis)"
                variant="subtle"
              >
                {{ ready?.checks?.redis === 'ok' ? 'Normal' : ready?.checks?.redis === 'error' ? 'Gangguan' : 'Tidak diketahui' }}
              </UBadge>
            </dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Koneksi WebSocket
            </dt>
            <dd class="text-default tabular-nums">
              {{ ready?.websocket_connections ?? 0 }}
            </dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Waktu pemeriksaan
            </dt>
            <dd class="text-default">
              {{ formatDateTime(ready?.time) }}
            </dd>
          </div>
        </dl>
      </UCard>

      <UCard :ui="{ body: 'space-y-3' }">
        <template #header>
          <div class="flex items-center gap-2">
            <UIcon
              name="i-lucide-map"
              class="size-4 text-primary"
            />
            <span class="text-sm font-medium text-highlighted">Geofence Aktif</span>
          </div>
        </template>

        <USkeleton
          v-if="geofencePending && !geofence"
          class="h-24"
        />

        <dl
          v-else
          class="space-y-2 text-sm"
        >
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Nama wilayah
            </dt>
            <dd class="text-default">
              {{ geofence?.name || '-' }}
            </dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Jumlah polygon
            </dt>
            <dd class="text-default tabular-nums">
              {{ geofence?.polygons?.length ?? 0 }}
            </dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Total titik
            </dt>
            <dd class="text-default tabular-nums">
              {{ geofencePointCount }}
            </dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-dimmed">
              Diperbarui
            </dt>
            <dd class="text-default">
              {{ formatDateTime(geofence?.updated_at) }}
            </dd>
          </div>
        </dl>
        <UButton
          to="/geofence"
          color="neutral"
          variant="subtle"
          icon="i-lucide-pencil"
          label="Kelola Geofence"
          block
          class="justify-center"
        />
      </UCard>

      <UCard :ui="{ body: 'space-y-3' }">
        <template #header>
          <div class="flex items-center gap-2">
            <UIcon
              name="i-lucide-user-cog"
              class="size-4 text-primary"
            />
            <span class="text-sm font-medium text-highlighted">Sesi Administrator</span>
          </div>
        </template>

        <div class="flex items-center gap-3">
          <UAvatar
            :alt="auth.user.value?.full_name ?? 'Admin'"
            size="lg"
          />
          <div class="min-w-0">
            <p class="truncate text-sm font-medium text-highlighted">
              {{ auth.user.value?.full_name ?? 'Administrator' }}
            </p>
            <p class="truncate text-xs text-dimmed">
              {{ auth.user.value?.id ?? '-' }}
            </p>
          </div>
        </div>

        <div class="flex flex-wrap gap-1.5">
          <UBadge
            v-for="role in auth.user.value?.roles ?? []"
            :key="role"
            color="neutral"
            variant="subtle"
          >
            {{ role }}
          </UBadge>
        </div>

        <div class="flex items-center justify-between text-sm">
          <span class="text-dimmed">Peran aktif</span>
          <UBadge
            color="primary"
            variant="subtle"
          >
            {{ auth.activeRole.value ?? 'ADMIN' }}
          </UBadge>
        </div>
      </UCard>
    </div>
  </div>
</template>
