<script setup lang="ts">
/**
 * Pengumuman operasional: buat pengumuman baru dan telusuri riwayat publikasi.
 */
import type { Announcement } from '~/types/api'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Pengumuman',
  pageDescription: 'Kirim informasi operasional ke penumpang dan driver'
})

const api = useApi()

const { data, pending, error, refresh } = useAsyncData(
  'admin-announcements',
  () => api.listAnnouncements(),
  { default: () => ({ items: [] }) }
)

/** Daftar pengumuman terbaru di atas. */
const announcements = computed<Announcement[]>(() => {
  return [...(data.value?.items ?? [])].sort((a, b) => {
    const left = a.published_at ? Date.parse(a.published_at) : 0
    const right = b.published_at ? Date.parse(b.published_at) : 0
    return right - left
  })
})

/** Menambahkan pengumuman baru ke bagian teratas daftar. */
function onCreated(created: Announcement) {
  data.value = { items: [created, ...(data.value?.items ?? [])] }
}
</script>

<template>
  <div class="space-y-6">
    <div class="grid gap-4 lg:grid-cols-5">
      <AnnouncementForm @created="onCreated" />

      <div class="space-y-4 lg:col-span-3">
        <ErrorBanner
          v-if="error"
          :message="error.message"
        />

        <AnnouncementList
          :announcements="announcements"
          :loading="pending"
          @refresh="refresh()"
        />
      </div>
    </div>
  </div>
</template>
