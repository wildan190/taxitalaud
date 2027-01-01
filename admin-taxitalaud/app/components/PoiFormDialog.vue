<script setup lang="ts">
/**
 * Dialog tambah/ubah titik penting (POI).
 * Dipakai untuk membuat POI baru maupun menyunting POI yang sudah ada.
 */
import type { Poi, PoiCategory, PoiInput } from '~/types/api'

/** Pengendali buka/tutup dialog dari halaman induk. */
const open = defineModel<boolean>('open', { required: true })

/** POI yang sedang disunting; `null` berarti mode tambah. */
const props = defineProps<{
  poi?: Poi | null
}>()

const emit = defineEmits<{
  /** Dikirim setelah POI berhasil dibuat/diubah. */
  saved: [poi: Poi]
}>()

const api = useApi()
const toast = useToast()

/** Pilihan kategori POI. */
const categoryOptions: { label: string, value: PoiCategory }[] = [
  { label: 'Pelabuhan', value: 'PORT' },
  { label: 'Bandara', value: 'AIRPORT' },
  { label: 'Pasar', value: 'MARKET' },
  { label: 'Rumah Sakit', value: 'HOSPITAL' },
  { label: 'Sekolah', value: 'SCHOOL' },
  { label: 'Pemerintahan', value: 'GOVERNMENT' },
  { label: 'Hotel', value: 'HOTEL' },
  { label: 'Wisata', value: 'TOURISM' },
  { label: 'Terminal', value: 'TERMINAL' }
]

const form = reactive<PoiInput>({
  name: '',
  category: 'PORT',
  island: '',
  address: '',
  lat: 0,
  lng: 0
})

const submitting = ref(false)
const errorMessage = ref<string | null>(null)

/** Apakah dialog sedang dalam mode ubah. */
const isEdit = computed(() => Boolean(props.poi?.id))

// Setel ulang formulir setiap kali dialog dibuka.
watch(open, (value) => {
  if (!value) return
  const source = props.poi
  Object.assign(form, {
    name: source?.name ?? '',
    category: source?.category ?? 'PORT',
    island: source?.island ?? '',
    address: source?.address ?? '',
    lat: source?.lat ?? 0,
    lng: source?.lng ?? 0
  })
  errorMessage.value = null
})

/** Validasi ringan sebelum dikirim ke server. */
function validate(): string | null {
  if (form.name.trim().length < 3) return 'Nama POI minimal 3 karakter.'
  if (!form.island.trim()) return 'Nama pulau wajib diisi.'
  if (!Number.isFinite(form.lat) || form.lat < -90 || form.lat > 90) return 'Lintang harus berada antara -90 dan 90.'
  if (!Number.isFinite(form.lng) || form.lng < -180 || form.lng > 180) return 'Bujur harus berada antara -180 dan 180.'
  return null
}

/** Mengirim permintaan pembuatan/perubahan POI. */
async function submit() {
  const validationError = validate()
  errorMessage.value = validationError
  if (validationError) return

  const payload: PoiInput = {
    name: form.name.trim(),
    category: form.category,
    island: form.island.trim(),
    address: form.address?.trim() || undefined,
    lat: form.lat,
    lng: form.lng
  }

  submitting.value = true
  try {
    const saved = props.poi?.id
      ? await api.updatePoi(props.poi.id, payload)
      : await api.createPoi(payload)
    toast.add({
      title: isEdit.value ? 'POI diperbarui' : 'POI ditambahkan',
      description: `${saved.name} tersimpan di data titik penting.`,
      color: 'success',
      icon: 'i-lucide-circle-check'
    })
    emit('saved', saved)
    open.value = false
  } catch (error) {
    const apiError = toApiRequestError(error)
    errorMessage.value = errorCodeMessage(apiError.code) ?? apiError.message
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <UModal
    v-model:open="open"
    :title="isEdit ? 'Ubah POI' : 'Tambah POI'"
    description="Titik penting di Kepulauan Talaud, mis. pelabuhan, pasar, atau bandara."
    :ui="{ content: 'sm:max-w-2xl' }"
  >
    <template #body>
      <UForm
        :state="form"
        class="space-y-5"
        @submit="submit"
      >
        <ErrorBanner
          v-if="errorMessage"
          :message="errorMessage"
        />

        <div class="grid gap-3 sm:grid-cols-2">
          <UFormField
            label="Nama"
            name="name"
            required
          >
            <UInput
              v-model="form.name"
              class="w-full"
              placeholder="mis. Pelabuhan Melonguane"
            />
          </UFormField>

          <UFormField
            label="Kategori"
            name="category"
            required
          >
            <USelect
              v-model="form.category"
              :items="categoryOptions"
              class="w-full"
            />
          </UFormField>

          <UFormField
            label="Pulau"
            name="island"
            required
          >
            <UInput
              v-model="form.island"
              class="w-full"
              placeholder="mis. Karakelang"
            />
          </UFormField>

          <UFormField
            label="Alamat"
            name="address"
          >
            <UInput
              v-model="form.address"
              class="w-full"
              placeholder="mis. Kel. Melonguane, Kec. Melonguane"
            />
          </UFormField>
        </div>

        <USeparator label="Koordinat" />

        <div class="grid gap-3 sm:grid-cols-2">
          <UFormField
            label="Lintang (lat)"
            name="lat"
            required
          >
            <UInput
              v-model.number="form.lat"
              type="number"
              step="0.000001"
              class="w-full"
              placeholder="mis. 4.0101"
            />
          </UFormField>

          <UFormField
            label="Bujur (lng)"
            name="lng"
            required
          >
            <UInput
              v-model.number="form.lng"
              type="number"
              step="0.000001"
              class="w-full"
              placeholder="mis. 126.6805"
            />
          </UFormField>
        </div>
      </UForm>
    </template>

    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton
          color="neutral"
          variant="subtle"
          label="Batal"
          @click="open = false"
        />
        <UButton
          :icon="isEdit ? 'i-lucide-save' : 'i-lucide-plus'"
          :label="isEdit ? 'Simpan perubahan' : 'Tambah POI'"
          :loading="submitting"
          @click="submit"
        />
      </div>
    </template>
  </UModal>
</template>
