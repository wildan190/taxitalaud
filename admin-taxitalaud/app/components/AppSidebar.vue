<script setup lang="ts">
/**
 * Bilah navigasi samping admin.
 *
 * Sidebar dipatok (`sticky`) setinggi viewport agar tidak ikut tergulir saat
 * konten halaman digulir; daftar menunya tetap dapat digulir sendiri bila
 * melebihi tinggi layar.
 */
const auth = useAuth()
const router = useRouter()

// Daftar menu utama admin.
const items = [
  { label: 'Dashboard', icon: 'i-lucide-layout-dashboard', to: '/' },
  { label: 'Driver', icon: 'i-lucide-id-card', to: '/drivers' },
  { label: 'Monitoring', icon: 'i-lucide-activity', to: '/monitoring' },
  { label: 'Riwayat Trip', icon: 'i-lucide-route', to: '/trips' },
  { label: 'Tarif', icon: 'i-lucide-tags', to: '/pricing' },
  { label: 'Pembayaran', icon: 'i-lucide-wallet', to: '/payment' },
  { label: 'Geofence', icon: 'i-lucide-map', to: '/geofence' },
  { label: 'POI', icon: 'i-lucide-map-pin', to: '/poi' },
  { label: 'Voucher', icon: 'i-lucide-ticket', to: '/vouchers' },
  { label: 'Top-up Saldo', icon: 'i-lucide-wallet', to: '/topups' },
  { label: 'Pengumuman', icon: 'i-lucide-megaphone', to: '/announcements' },
  { label: 'Audit', icon: 'i-lucide-scroll-text', to: '/audit' },
  { label: 'Pengaturan', icon: 'i-lucide-settings', to: '/settings' }
]

/** Keluar dari sesi lalu kembali ke halaman login. */
async function handleLogout() {
  await auth.logout()
  await router.push('/login')
}
</script>

<template>
  <aside class="sticky top-0 hidden h-screen w-64 shrink-0 flex-col border-r border-default bg-elevated/30 lg:flex">
    <div class="flex items-center gap-2 px-4 h-16 border-b border-default">
      <UIcon
        name="i-lucide-car-taxi-front"
        class="size-6 text-primary"
      />
      <div class="leading-tight">
        <p class="text-sm font-semibold text-highlighted">
          Taxi Talaud
        </p>
        <p class="text-xs text-dimmed">
          Panel Admin
        </p>
      </div>
    </div>

    <div class="flex-1 overflow-y-auto p-3">
      <UNavigationMenu
        :items="items"
        orientation="vertical"
        :ui="{ link: 'min-h-9' }"
      />
    </div>

    <div class="border-t border-default p-3">
      <div class="flex items-center gap-2 px-2 py-1">
        <UAvatar
          :alt="auth.user.value?.full_name ?? 'Admin'"
          size="xs"
        />
        <div class="min-w-0 flex-1">
          <p class="text-xs font-medium text-highlighted truncate">
            {{ auth.user.value?.full_name ?? 'Admin' }}
          </p>
          <p class="text-xs text-dimmed truncate">
            {{ auth.activeRole.value ?? 'ADMIN' }}
          </p>
        </div>
      </div>
      <UButton
        block
        color="neutral"
        variant="ghost"
        icon="i-lucide-log-out"
        label="Keluar"
        class="mt-2 justify-start"
        @click="handleLogout"
      />
    </div>
  </aside>
</template>
