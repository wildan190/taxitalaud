<script setup lang="ts">
/**
 * Detail driver: profil, dokumen verifikasi, posisi terakhir, dan aksi verifikasi.
 */
import type { DriverDocumentType } from '~/types/api'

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

/** Label Bahasa Indonesia untuk jenis dokumen. */
function documentLabel(type: DriverDocumentType | string): string {
  switch (type) {
    case 'SIM':
      return 'Surat Izin Mengemudi'
    case 'STNK':
      return 'STNK Kendaraan'
    case 'KTP':
      return 'Kartu Tanda Penduduk'
    case 'SKCK':
      return 'Surat Keterangan Catatan Kepolisian'
    case 'FOTO_KENDARAAN':
      return 'Foto Kendaraan'
    case 'SELFIE':
      return 'Foto Diri'
    default:
      return String(type)
  }
}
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
        <UCard class="lg:col-span-2">
          <div class="flex items-start gap-4">
            <UAvatar
              :alt="driver.full_name"
              size="lg"
            />
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="text-base font-semibold text-highlighted">
                  {{ driver.full_name }}
                </h2>
                <StatusBadge
                  :status="driver.status"
                  type="driver"
                />
                <UBadge
                  :color="driver.is_online ? 'success' : 'neutral'"
                  variant="subtle"
                >
                  {{ driver.is_online ? 'Online' : 'Offline' }}
                </UBadge>
              </div>
              <p class="mt-1 text-sm text-muted">
                {{ driver.phone || '-' }}
              </p>
            </div>
          </div>

          <dl class="mt-5 grid gap-4 sm:grid-cols-2">
            <div>
              <dt class="text-xs text-dimmed">
                Jenis layanan
              </dt>
              <dd class="text-sm text-default">
                {{ vehicleTypeLabel(driver.vehicle_type) }}
              </dd>
            </div>
            <div>
              <dt class="text-xs text-dimmed">
                Nomor polisi
              </dt>
              <dd class="text-sm text-default">
                {{ driver.vehicle_plate || '-' }}
              </dd>
            </div>
            <div>
              <dt class="text-xs text-dimmed">
                Merek / warna
              </dt>
              <dd class="text-sm text-default">
                {{ [driver.vehicle_brand, driver.vehicle_color].filter(Boolean).join(' · ') || '-' }}
              </dd>
            </div>
            <div>
              <dt class="text-xs text-dimmed">
                Nomor SIM
              </dt>
              <dd class="text-sm text-default">
                {{ driver.license_number || '-' }}
              </dd>
            </div>
            <div>
              <dt class="text-xs text-dimmed">
                Rating
              </dt>
              <dd class="flex items-center gap-1 text-sm tabular-nums text-default">
                <UIcon
                  v-if="driver.rating"
                  name="i-lucide-star"
                  class="size-3.5 text-warning"
                />
                <span>{{ driver.rating ? driver.rating.toFixed(1) : '-' }}</span>
                <span class="text-xs text-dimmed">
                  {{ driver.rating_count ? `dari ${driver.rating_count} penilaian` : 'belum ada penilaian' }}
                </span>
              </dd>
            </div>
            <div>
              <dt class="text-xs text-dimmed">
                Total trip
              </dt>
              <dd class="text-sm tabular-nums text-default">
                {{ driver.total_trips ?? 0 }}
              </dd>
            </div>
            <div>
              <dt class="text-xs text-dimmed">
                Lokasi terakhir
              </dt>
              <dd class="text-sm text-default">
                {{ formatCoordinate(driver.last_point?.lat, driver.last_point?.lng) }}
              </dd>
            </div>
            <div>
              <dt class="text-xs text-dimmed">
                Waktu lokasi
              </dt>
              <dd class="text-sm text-default">
                {{ formatDateTime(driver.last_location_at) }}
              </dd>
            </div>
            <div>
              <dt class="text-xs text-dimmed">
                Terdaftar
              </dt>
              <dd class="text-sm text-default">
                {{ formatDateTime(driver.created_at) }}
              </dd>
            </div>
          </dl>
        </UCard>

        <TalaudMap
          :polygons="geofence?.polygons ?? []"
          :bbox="geofence?.bbox ?? null"
          :markers="markers"
          max-height-class="max-h-[320px]"
        />
      </div>

      <UCard :ui="{ body: 'p-0 sm:p-0' }">
        <template #header>
          <div class="flex items-center gap-2">
            <UIcon
              name="i-lucide-file-check"
              class="size-4 text-primary"
            />
            <span class="text-sm font-medium text-highlighted">Dokumen Verifikasi</span>
            <UBadge
              color="neutral"
              variant="subtle"
            >
              {{ documents.length }}
            </UBadge>
          </div>
        </template>

        <ul
          v-if="documents.length > 0"
          class="divide-y divide-default"
        >
          <li
            v-for="document in documents"
            :key="document.id"
            class="flex flex-wrap items-center justify-between gap-3 px-4 py-3"
          >
            <div class="min-w-0">
              <p class="text-sm font-medium text-highlighted">
                {{ documentLabel(document.doc_type) }}
              </p>
              <p class="text-xs text-dimmed">
                Diunggah {{ formatDateTime(document.created_at) }}
              </p>
              <p
                v-if="document.note"
                class="mt-1 text-xs text-muted"
              >
                Catatan: {{ document.note }}
              </p>
            </div>
            <div class="flex items-center gap-2">
              <StatusBadge
                :status="document.status"
                type="driver"
              />
              <UButton
                :to="document.file_url"
                target="_blank"
                rel="noopener"
                color="neutral"
                variant="subtle"
                icon="i-lucide-external-link"
                label="Buka berkas"
              />
            </div>
          </li>
        </ul>

        <EmptyState
          v-else
          icon="i-lucide-file-x"
          title="Belum ada dokumen"
          description="Driver belum mengunggah dokumen verifikasi."
        />
      </UCard>

      <DriverVerifyDialog
        v-model:open="verifyOpen"
        :driver="driver"
        @verified="refresh()"
      />
    </template>
  </div>
</template>
