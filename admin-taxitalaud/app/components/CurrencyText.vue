<script setup lang="ts">
/**
 * Menampilkan nilai Rupiah dengan format Indonesia.
 */
const props = defineProps<{
  /** Nilai dalam satuan Rupiah. */
  value?: number | null
}>()

const text = computed(() => formatRupiah(props.value))
</script>

<template>
  <span class="tabular-nums font-medium">{{ text }}</span>
</template>
