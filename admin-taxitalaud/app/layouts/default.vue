<script setup lang="ts">
// Tata letak utama admin: membaca judul halaman dari meta rute.
const route = useRoute()

const title = computed(() => (route.meta.pageTitle as string | undefined) ?? 'Panel Admin')
const description = computed(() => (route.meta.pageDescription as string | undefined) ?? '')
</script>

<template>
  <AdminLayout
    :title="title"
    :description="description"
  >
    <slot />
  </AdminLayout>
</template>
