<script setup lang="ts">
/**
 * Kartu indikator kinerja (KPI) untuk dashboard.
 */
const props = defineProps<{
  /** Judul indikator. */
  title: string
  /** Nilai yang sudah terformat. */
  value: string
  /** Ikon Nuxt UI (mis. `i-lucide-car`). */
  icon?: string
  /** Keterangan tambahan di bawah nilai. */
  hint?: string
  /** Warna ikon. */
  color?: 'primary' | 'success' | 'info' | 'warning' | 'error' | 'neutral'
}>()

const colorClass = computed(() => {
  switch (props.color) {
    case 'success':
      return 'text-success'
    case 'info':
      return 'text-info'
    case 'warning':
      return 'text-warning'
    case 'error':
      return 'text-error'
    case 'neutral':
      return 'text-muted'
    default:
      return 'text-primary'
  }
})
</script>

<template>
  <UCard>
    <div class="flex items-start justify-between gap-4">
      <div class="min-w-0">
        <p class="text-sm text-muted truncate">
          {{ title }}
        </p>
        <p class="mt-1 text-2xl font-semibold text-highlighted tabular-nums">
          {{ value }}
        </p>
        <p
          v-if="hint"
          class="mt-1 text-xs text-dimmed"
        >
          {{ hint }}
        </p>
      </div>
      <UIcon
        v-if="icon"
        :name="icon"
        :class="['size-6 shrink-0', colorClass]"
      />
    </div>
  </UCard>
</template>
