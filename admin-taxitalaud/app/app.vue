<script setup lang="ts">
// Konfigurasi head global untuk aplikasi admin.
useHead({
  htmlAttrs: { lang: 'id' },
  meta: [{ name: 'viewport', content: 'width=device-width, initial-scale=1' }],
  link: [{ rel: 'icon', href: '/favicon.ico' }]
})

useSeoMeta({
  title: 'Panel Admin — Taxi Talaud',
  description: 'Panel operasional Taxi Talaud: verifikasi driver, tarif, geofence, dan monitoring trip.'
})
</script>

<template>
  <UApp>
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
  </UApp>
</template>
