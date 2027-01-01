<script setup lang="ts">
/**
 * Kartu ringkasan sesi administrator.
 */
import type { AuthUser } from '~/types/api'

defineProps<{
  /** Pengguna yang sedang masuk. */
  user: AuthUser | null
  /** Peran aktif pengguna. */
  activeRole?: string | null
}>()
</script>

<template>
  <UCard :ui="{ body: 'space-y-3' }">
    <template #header>
      <div class="flex items-center gap-2">
        <UIcon
          name="i-lucide-user-cog"
          class="size-4 text-primary"
        />
        <span class="text-sm font-medium text-highlighted">Sesi Administrator</span>
      </div>
    </template>

    <div class="flex items-center gap-3">
      <UAvatar
        :alt="user?.full_name ?? 'Admin'"
        size="lg"
      />
      <div class="min-w-0">
        <p class="truncate text-sm font-medium text-highlighted">
          {{ user?.full_name ?? 'Administrator' }}
        </p>
        <p class="truncate text-xs text-dimmed">
          {{ user?.id ?? '-' }}
        </p>
      </div>
    </div>

    <div class="flex flex-wrap gap-1.5">
      <UBadge
        v-for="role in user?.roles ?? []"
        :key="role"
        color="neutral"
        variant="subtle"
      >
        {{ role }}
      </UBadge>
    </div>

    <div class="flex items-center justify-between text-sm">
      <span class="text-dimmed">Peran aktif</span>
      <UBadge
        color="primary"
        variant="subtle"
      >
        {{ activeRole ?? 'ADMIN' }}
      </UBadge>
    </div>
  </UCard>
</template>
