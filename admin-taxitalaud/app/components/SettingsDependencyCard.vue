<script setup lang="ts">
/**
 * Kartu ringkasan ketergantungan layanan.
 */
import type { ReadyResponse } from '~/types/api'

defineProps<{
  /** Respons `GET /readyz`. */
  ready: ReadyResponse | null
  /** Menandakan proses pemuatan data. */
  loading?: boolean
}>()

/** Warna badge untuk hasil pemeriksaan komponen. */
function checkColor(value?: string): 'success' | 'error' | 'neutral' {
  if (value === 'ok') return 'success'
  if (value === 'error') return 'error'
  return 'neutral'
}
</script>

<template>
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
      v-if="loading && !ready"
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
</template>
