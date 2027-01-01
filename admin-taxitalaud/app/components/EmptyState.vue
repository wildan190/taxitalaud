<script setup lang="ts">
/**
 * Tampilan kosong untuk tabel/daftar tanpa data.
 * Memakai skeleton-friendly layout: ringkas, tanpa teks besar.
 */
defineProps<{
  /** Judul singkat keadaan kosong. */
  title?: string
  /** Penjelasan tambahan. */
  description?: string
  /** Ikon Nuxt UI. */
  icon?: string
}>()
</script>

<template>
  <div class="flex flex-col items-center justify-center gap-2 px-4 py-10 text-center">
    <UIcon
      :name="icon ?? 'i-lucide-inbox'"
      class="size-8 text-dimmed"
    />
    <p class="text-sm font-medium text-highlighted">
      {{ title ?? 'Belum ada data' }}
    </p>
    <p
      v-if="description"
      class="max-w-md text-xs text-muted"
    >
      {{ description }}
    </p>
    <slot />
  </div>
</template>
