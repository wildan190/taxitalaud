<script setup lang="ts">
/**
 * Detail driver: profil, dokumen verifikasi, posisi terakhir, dan aksi verifikasi.
 */
definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Detail Driver',
  pageDescription: 'Profil, dokumen verifikasi, dan posisi terakhir'
})

const route = useRoute()
const api = useApi()
const router = useRouter()

/** ID driver dari parameter rute. */
const driverId = computed(() => String(route.params.driverId ?? ''))

const { data, pending, error, refresh } = useAsyncData(
  `admin-driver-${driverId.value}`,
  () => api.getDriver(driverId.value),
  { watch: [driverId] }
)

const { data: geofence } = useAsyncData(
  'admin-geofence-detail',
  () => api.getGeofence()
)

/** Profil driver. */
const driver = computed(() => data.value?.driver ?? null)
/** Dokumen verifikasi driver. */
const documents = computed(() => data.value?.documents ?? [])

/** Penanda peta untuk posisi terakhir driver. */
const markers = computed(() => {
  const point = driver.value?.last_point
  if (!point) return []
  return [{
    id: driver.value!.user_id,
    lat: point.lat,
    lng: point.lng,
    label: `${driver.value!.full_name} · ${formatDateTime(driver.value!.last_location_at)}`,
    tone: 'primary' as const
  }]
})

const verifyOpen = ref(false)
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center gap-2">
      <UButton
        color="neutral"
        variant="subtle"
        icon="i-lucide-arrow-left"
        label="Kembali"
        @click="router.push('/drivers')"
      />
      <UButton
        v-if="driver"
        icon="i-lucide-shield-check"
        label="Verifikasi"
        @click="verifyOpen = true"
      />
      <UButton
        color="neutral"
        variant="subtle"
        icon="i-lucide-refresh-cw"
        aria-label="Muat ulang"
        :loading="pending"
        @click="refresh()"
      />
    </div>

    <ErrorBanner
      v-if="error"
      :message="error.message"
    />

    <USkeleton
      v-if="pending && !driver"
      class="h-40 w-full"
    />

    <template v-if="driver">
      <div class="grid gap-4 lg:grid-cols-3">
        <DriverProfileCard
          :driver="driver"
          class="lg:col-span-2"
        />

        <TalaudMap
          :polygons="geofence?.polygons ?? []"
          :bbox="geofence?.bbox ?? null"
          :markers="markers"
          max-height-class="max-h-[320px]"
        />
      </div>

      <DriverDocumentsCard :documents="documents" />

      <DriverVerifyDialog
        v-model:open="verifyOpen"
        :driver="driver"
        @verified="refresh()"
      />
    </template>
  </div>
</template>
