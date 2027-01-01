<script setup lang="ts">
/**
 * Kartu riwayat pengumuman operasional.
 */
import type { Announcement } from '~/types/api'

defineProps<{
  /** Daftar pengumuman yang ditampilkan. */
  announcements: Announcement[]
  /** Menandakan proses pemuatan data. */
  loading?: boolean
}>()

const emit = defineEmits<{
  /** Diminta memuat ulang daftar pengumuman. */
  refresh: []
}>()
</script>

<template>
  <UCard :ui="{ body: 'p-0 sm:p-0' }">
    <template #header>
      <div class="flex items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <UIcon
            name="i-lucide-list"
            class="size-4 text-primary"
          />
          <span class="text-sm font-medium text-highlighted">Riwayat Pengumuman</span>
          <UBadge
            color="neutral"
            variant="subtle"
          >
            {{ announcements.length }}
          </UBadge>
        </div>
        <UButton
          color="neutral"
          variant="subtle"
          icon="i-lucide-refresh-cw"
          label="Muat Ulang"
          :loading="loading"
          @click="emit('refresh')"
        />
      </div>
    </template>

    <USkeleton
      v-if="loading && announcements.length === 0"
      class="m-4 h-32"
    />

    <ul
      v-else-if="announcements.length > 0"
      class="divide-y divide-default"
    >
      <li
        v-for="item in announcements"
        :key="item.id"
        class="px-4 py-3"
      >
        <div class="flex items-start justify-between gap-3">
          <p class="text-sm font-medium text-highlighted">
            {{ item.title }}
          </p>
          <UBadge
            :color="severityColor(item.severity)"
            variant="subtle"
          >
            {{ severityLabel(item.severity) }}
          </UBadge>
        </div>
        <p class="mt-1 whitespace-pre-line text-sm text-muted">
          {{ item.body }}
        </p>
        <div class="mt-2 flex items-center gap-3 text-xs text-dimmed">
          <span class="flex items-center gap-1">
            <UIcon
              name="i-lucide-users"
              class="size-3.5"
            />
            {{ audienceLabel(item.audience) }}
          </span>
          <span class="flex items-center gap-1">
            <UIcon
              name="i-lucide-clock"
              class="size-3.5"
            />
            {{ formatDateTime(item.published_at) }}
          </span>
          <UBadge
            v-if="!item.active"
            color="neutral"
            variant="subtle"
          >
            Nonaktif
          </UBadge>
        </div>
      </li>
    </ul>

    <EmptyState
      v-else
      icon="i-lucide-megaphone"
      title="Belum ada pengumuman"
      description="Pengumuman yang diterbitkan akan muncul di sini."
    />
  </UCard>
</template>
