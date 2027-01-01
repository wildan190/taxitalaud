<script setup lang="ts">
/**
 * Banner kesalahan yang menampilkan pesan, kode, dan request id bila ada.
 */
const props = defineProps<{
  /** Pesan kesalahan utama. */
  message?: string | null
  /** Kode kesalahan dari API. */
  code?: string | null
  /** ID permintaan untuk penelusuran. */
  requestId?: string | null
}>()

const text = computed(() => {
  if (props.message) return props.message
  return errorCodeMessage(props.code ?? undefined) ?? 'Terjadi kesalahan.'
})
</script>

<template>
  <UAlert
    v-if="message || code"
    color="error"
    variant="subtle"
    icon="i-lucide-triangle-alert"
    :title="text"
  >
    <template #description>
      <span
        v-if="code || requestId"
        class="text-xs"
      >
        <span v-if="code">Kode: {{ code }}</span>
        <span v-if="requestId"> · Request ID: {{ requestId }}</span>
      </span>
    </template>
  </UAlert>
</template>
