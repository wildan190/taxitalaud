<script setup lang="ts">
/**
 * Kartu ringkasan geofence aktif.
 */
import type { Geofence } from '~/types/api'

const props = defineProps<{
  /** Konfigurasi geofence publik. */
  geofence: Geofence | null
  /** Menandakan proses pemuatan data. */
  loading?: boolean
}>()

/** Jumlah titik pada seluruh polygon geofence. */
const geofencePointCount = computed(() =>
  (props.geofence?.polygons ?? []).reduce((sum, ring) => sum + ring.length, 0)
)
</script>

<template>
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
      v-if="loading && !geofence"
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
</template>
