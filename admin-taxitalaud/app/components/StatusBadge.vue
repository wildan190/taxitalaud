<script setup lang="ts">
/**
 * Badge status generik dengan label & warna Bahasa Indonesia.
 */
interface Props {
  /** Nilai status mentah dari API. */
  status?: string | null
  /** Jenis status untuk memilih pemetaan label. */
  type?: 'trip' | 'driver' | 'severity' | 'audience'
}

const props = withDefaults(defineProps<Props>(), {
  status: null,
  type: 'trip'
})

const label = computed(() => {
  switch (props.type) {
    case 'driver':
      return driverStatusLabel(props.status)
    case 'severity':
      return severityLabel(props.status)
    case 'audience':
      return audienceLabel(props.status)
    default:
      return tripStatusLabel(props.status)
  }
})

const color = computed(() => {
  switch (props.type) {
    case 'driver':
      return driverStatusColor(props.status)
    case 'severity':
      return severityColor(props.status)
    default:
      return tripStatusColor(props.status)
  }
})
</script>

<template>
  <UBadge
    :color="color"
    variant="subtle"
    class="font-medium"
  >
    {{ label }}
  </UBadge>
</template>
