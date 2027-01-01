<script setup lang="ts">
/**
 * Kerangka tata letak halaman admin: sidebar + bilah atas + area konten.
 */
defineProps<{
  /** Judul halaman yang ditampilkan di bilah atas. */
  title?: string
  /** Deskripsi singkat halaman. */
  description?: string
}>()

const auth = useAuth()
const router = useRouter()

/** Keluar dari sesi lalu kembali ke halaman login. */
async function handleLogout() {
  await auth.logout()
  await router.push('/login')
}

// Menu bilah atas untuk layar kecil.
const mobileItems = [
  { label: 'Dashboard', to: '/', icon: 'i-lucide-layout-dashboard' },
  { label: 'Driver', to: '/drivers', icon: 'i-lucide-id-card' },
  { label: 'Monitoring', to: '/monitoring', icon: 'i-lucide-activity' },
  { label: 'Riwayat Trip', to: '/trips', icon: 'i-lucide-route' },
  { label: 'Tarif', to: '/pricing', icon: 'i-lucide-tags' },
  { label: 'Geofence', to: '/geofence', icon: 'i-lucide-map' },
  { label: 'Pengumuman', to: '/announcements', icon: 'i-lucide-megaphone' },
  { label: 'Audit', to: '/audit', icon: 'i-lucide-scroll-text' },
  { label: 'Pengaturan', to: '/settings', icon: 'i-lucide-settings' }
]
</script>

<template>
  <div class="flex min-h-screen bg-default">
    <AppSidebar />

    <div class="flex min-w-0 flex-1 flex-col">
      <header class="flex h-16 items-center justify-between gap-4 border-b border-default px-4 lg:px-6">
        <div class="min-w-0">
          <h1 class="text-base font-semibold text-highlighted truncate">
            {{ title }}
          </h1>
          <p
            v-if="description"
            class="text-xs text-dimmed truncate"
          >
            {{ description }}
          </p>
        </div>

        <div class="flex items-center gap-2">
          <UDropdownMenu
            :items="mobileItems"
            class="lg:hidden"
          >
            <UButton
              color="neutral"
              variant="ghost"
              icon="i-lucide-menu"
              aria-label="Menu"
            />
          </UDropdownMenu>
          <UBadge
            color="primary"
            variant="subtle"
          >
            {{ auth.activeRole.value ?? 'ADMIN' }}
          </UBadge>
          <UButton
            class="lg:hidden"
            color="neutral"
            variant="ghost"
            icon="i-lucide-log-out"
            aria-label="Keluar"
            @click="handleLogout"
          />
        </div>
      </header>

      <main class="flex-1 px-4 py-6 lg:px-6">
        <slot />
      </main>
    </div>
  </div>
</template>
