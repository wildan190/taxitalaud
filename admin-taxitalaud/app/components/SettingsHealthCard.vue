<script setup lang="ts">
/**
 * Kartu ringkasan kesehatan API.
 */
import type { HealthResponse } from '~/types/api'

defineProps<{
  /** Respons `GET /healthz`. */
  health: HealthResponse | null
  /** Menandakan proses pemuatan data. */
  loading?: boolean
}>()
</script>

<template>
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
      v-if="loading && !health"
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
            :color="health?.status === 'ok' ? 'success' : health?.status === 'degraded' ? 'warning' : 'neutral'"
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
</template>
