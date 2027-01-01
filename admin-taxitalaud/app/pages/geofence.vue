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

/** Menambah cincin polygon baru. */
function addRing() {
  rings.value.push([{ lat: 0, lng: 0 }, { lat: 0, lng: 0 }, { lat: 0, lng: 0 }])
}

/** Menghapus cincin polygon. */
function removeRing(index: number) {
  rings.value.splice(index, 1)
}

/** Menambah titik ke cincin. */
function addPoint(ring: EditablePoint[]) {
  const last = ring[ring.length - 1] ?? { lat: 0, lng: 0 }
  ring.push({ lat: last.lat, lng: last.lng })
}

/** Menghapus titik dari cincin. */
function removePoint(ring: EditablePoint[], index: number) {
  ring.splice(index, 1)
}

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
        <UCard :ui="{ body: 'max-h-[520px] space-y-4 overflow-y-auto' }">
          <template #header>
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <UIcon
                  name="i-lucide-pentagon"
                  class="size-4 text-primary"
                />
                <span class="text-sm font-medium text-highlighted">Polygon Batas</span>
              </div>
              <UButton
                size="xs"
                color="neutral"
                variant="subtle"
                icon="i-lucide-plus"
                label="Tambah"
                @click="addRing"
              />
            </div>
          </template>

          <div v-if="rings.length === 0">
            <EmptyState
              icon="i-lucide-pentagon"
              title="Belum ada polygon"
              description="Tambahkan polygon untuk menandai batas wilayah layanan."
            >
              <UButton
                class="mt-2"
                size="sm"
                icon="i-lucide-plus"
                label="Tambah Polygon"
                @click="addRing"
              />
            </EmptyState>
          </div>

          <div
            v-for="(ring, ringIndex) in rings"
            :key="ringIndex"
            class="space-y-2 rounded-xl border border-default p-3"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium text-highlighted">Polygon {{ ringIndex + 1 }}</span>
              <div class="flex items-center gap-1">
                <UBadge
                  :color="ring.length < MIN_POINTS ? 'error' : 'neutral'"
                  variant="subtle"
                >
                  {{ ring.length }} titik
                </UBadge>
                <UButton
                  size="xs"
                  color="error"
                  variant="ghost"
                  icon="i-lucide-trash-2"
                  aria-label="Hapus polygon"
                  @click="removeRing(ringIndex)"
                />
              </div>
            </div>

            <div class="max-h-56 space-y-1.5 overflow-y-auto pr-1">
              <div
                v-for="(point, pointIndex) in ring"
                :key="pointIndex"
                class="flex items-center gap-1.5"
              >
                <UInput
                  v-model.number="point.lat"
                  type="number"
                  step="0.000001"
                  placeholder="Lat"
                  class="flex-1"
                >
                  <template #leading>
                    <span class="text-[10px] text-dimmed">Lat</span>
                  </template>
                </UInput>
                <UInput
                  v-model.number="point.lng"
                  type="number"
                  step="0.000001"
                  placeholder="Lng"
                  class="flex-1"
                >
                  <template #leading>
                    <span class="text-[10px] text-dimmed">Lng</span>
                  </template>
                </UInput>
                <UButton
                  size="xs"
                  color="neutral"
                  variant="ghost"
                  icon="i-lucide-x"
                  :disabled="ring.length <= MIN_POINTS"
                  aria-label="Hapus titik"
                  @click="removePoint(ring, pointIndex)"
                />
              </div>
            </div>

            <UButton
              size="xs"
              color="neutral"
              variant="subtle"
              icon="i-lucide-plus"
              label="Tambah Titik"
              block
              @click="addPoint(ring)"
            />
          </div>
        </UCard>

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
