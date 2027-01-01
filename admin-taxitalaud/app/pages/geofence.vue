<script setup lang="ts">
/**
 * Pengaturan geofence Kabupaten Kepulauan Talaud.
 * Menampilkan pratinjau peta dan memungkinkan penyuntingan polygon batas.
 */
import type { Geofence } from '~/types/api'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Geofence',
  pageDescription: 'Kelola batas wilayah layanan Taxi Talaud'
})

/** Jumlah titik minimum yang sah untuk sebuah polygon. */
const MIN_POINTS = 3

const api = useApi()
const toast = useToast()
const confirmDialog = useConfirm()

const { data, pending, error, refresh } = useAsyncData(
  'admin-geofence',
  () => api.getGeofence()
)

/** Satu titik dalam editor. */
interface EditablePoint {
  lat: number
  lng: number
}

/** Cincin polygon yang sedang disunting. */
const rings = ref<EditablePoint[][]>([])
const saving = ref(false)
const errorMessage = ref<string | null>(null)

/** Menyalin data server ke editor lokal. */
function hydrate(geofence?: Geofence | null) {
  rings.value = (geofence?.polygons ?? []).map(ring =>
    ring.map(pair => ({ lat: pair[0] ?? 0, lng: pair[1] ?? 0 }))
  )
}

watch(data, value => hydrate(value), { immediate: true, flush: 'sync' })

/** Polygon dalam format `[lat, lng]` untuk peta dan API. */
const polygons = computed<number[][][]>(() =>
  rings.value.map(ring => ring.map(point => [point.lat, point.lng]))
)

/** Apakah editor berbeda dari data server. */
const dirty = computed(() => JSON.stringify(polygons.value) !== JSON.stringify(data.value?.polygons ?? []))

/** Validasi sebelum menyimpan. */
function validate(): string | null {
  if (rings.value.length === 0) {
    return 'Minimal satu polygon batas wilayah harus diisi.'
  }
  for (let index = 0; index < rings.value.length; index += 1) {
    const ring = rings.value[index]!
    if (ring.length < MIN_POINTS) {
      return `Polygon ${index + 1} memerlukan minimal ${MIN_POINTS} titik.`
    }
    for (const point of ring) {
      if (!Number.isFinite(point.lat) || !Number.isFinite(point.lng)) {
        return `Terdapat koordinat tidak valid pada polygon ${index + 1}.`
      }
      if (point.lat < -90 || point.lat > 90 || point.lng < -180 || point.lng > 180) {
        return `Koordinat pada polygon ${index + 1} berada di luar rentang yang wajar.`
      }
    }
  }
  return null
}

/** Menyimpan perubahan geofence ke server. */
async function save() {
  const validationError = validate()
  errorMessage.value = validationError
  if (validationError) return

  const approved = await confirmDialog.confirm({
    title: 'Simpan batas geofence?',
    text: 'Perubahan batas wilayah langsung memengaruhi pemesanan trip baru.',
    confirmText: 'Simpan geofence'
  })
  if (!approved) return

  saving.value = true
  try {
    const updated = await api.updateGeofence({ polygons: polygons.value })
    hydrate(updated)
    toast.add({
      title: 'Geofence tersimpan',
      description: 'Batas wilayah layanan berhasil diperbarui.',
      color: 'success',
      icon: 'i-lucide-circle-check'
    })
  } catch (err) {
    const apiError = toApiRequestError(err)
    errorMessage.value = errorCodeMessage(apiError.code) ?? apiError.message
  } finally {
    saving.value = false
  }
}

/** Mengembalikan editor ke data server terakhir. */
function reset() {
  hydrate(data.value)
  errorMessage.value = null
}
</script>

<template>
  <div class="space-y-6">
    <UCard>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2 text-xs text-dimmed">
          <UIcon
            name="i-lucide-clock"
            class="size-3.5"
          />
          <span>Diperbarui {{ formatDateTime(data?.updated_at) }}</span>
        </div>
        <div class="flex items-center gap-2">
          <UButton
            color="neutral"
            variant="subtle"
            icon="i-lucide-rotate-ccw"
            label="Kembalikan"
            :disabled="!dirty || saving"
            @click="reset"
          />
          <UButton
            color="neutral"
            variant="subtle"
            icon="i-lucide-refresh-cw"
            label="Muat Ulang"
            :loading="pending"
            @click="refresh()"
          />
          <UButton
            icon="i-lucide-save"
            label="Simpan Geofence"
            :loading="saving"
            :disabled="!dirty"
            @click="save"
          />
        </div>
      </div>
    </UCard>

    <ErrorBanner
      v-if="error"
      :message="error.message"
    />
    <ErrorBanner
      v-if="errorMessage"
      :message="errorMessage"
    />

    <USkeleton
      v-if="pending && rings.length === 0"
      class="h-96 w-full"
    />

    <div
      v-else
      class="grid gap-4 lg:grid-cols-5"
    >
      <div class="lg:col-span-3">
        <TalaudMap
          :polygons="polygons"
          :bbox="null"
          :markers="[]"
          max-height-class="max-h-[560px]"
        />
      </div>

      <div class="space-y-4 lg:col-span-2">
        <GeofencePolygonEditor v-model="rings" />

        <UCard>
          <p class="text-xs text-dimmed">
            Masukkan koordinat dalam derajat desimal: lintang positif di utara khatulistiwa,
            bujur positif di timur. Setiap polygon minimal {{ MIN_POINTS }} titik.
          </p>
        </UCard>
      </div>
    </div>
  </div>
</template>
