<script setup lang="ts">
/**
 * Bilah filter daftar driver.
 * Nilai hanya dikirim ke server saat tombol "Terapkan" ditekan atau Enter.
 */
import type { DriverFilters, DriverStatus, VehicleType } from '~/types/api'

/**
 * Penanda opsi "semua" pada dropdown filter.
 * reka-ui menolak `value` berupa string kosong, sehingga dipakai penanda
 * khusus yang dikonversi menjadi `undefined` saat dikirim ke API.
 */
const ALL_OPTION = '__semua__'

/** Nilai filter status: salah satu status driver atau penanda "semua". */
type StatusFilter = DriverStatus | typeof ALL_OPTION
/** Nilai filter layanan: salah satu jenis layanan atau penanda "semua". */
type VehicleFilter = VehicleType | typeof ALL_OPTION

const props = defineProps<{
  /** Filter yang sedang aktif di halaman induk. */
  modelValue: DriverFilters
  /** Status pemuatan agar tombol menampilkan indikator. */
  loading?: boolean
}>()

const emit = defineEmits<{
  /** Filter baru yang siap dipakai. */
  apply: [value: DriverFilters]
  /** Permintaan mengosongkan filter. */
  reset: []
}>()

/** Pilihan status verifikasi. */
const statusOptions: { label: string, value: StatusFilter }[] = [
  { label: 'Semua status', value: ALL_OPTION },
  { label: 'Menunggu Verifikasi', value: 'PENDING' },
  { label: 'Disetujui', value: 'APPROVED' },
  { label: 'Ditolak', value: 'REJECTED' },
  { label: 'Ditangguhkan', value: 'SUSPENDED' }
]

/** Pilihan jenis layanan. */
const vehicleOptions: { label: string, value: VehicleFilter }[] = [
  { label: 'Semua layanan', value: ALL_OPTION },
  { label: 'Taksi', value: 'TAXI' },
  { label: 'Ojek', value: 'OJEK' }
]

/** Salinan kerja filter agar perubahan tidak langsung memicu permintaan. */
const form = reactive({
  q: props.modelValue.q ?? '',
  status: (props.modelValue.status ?? ALL_OPTION) as StatusFilter,
  vehicle_type: (props.modelValue.vehicle_type ?? ALL_OPTION) as VehicleFilter,
  online_only: props.modelValue.online_only ?? false
})

// Sinkronkan kembali bila filter induk berubah dari luar (mis. setelah reset).
watch(() => props.modelValue, (value) => {
  form.q = value.q ?? ''
  form.status = (value.status ?? ALL_OPTION) as StatusFilter
  form.vehicle_type = (value.vehicle_type ?? ALL_OPTION) as VehicleFilter
  form.online_only = value.online_only ?? false
}, { deep: true })

/** Mengirim filter terbaru ke halaman induk. */
function apply() {
  emit('apply', {
    q: form.q.trim() || undefined,
    status: form.status === ALL_OPTION ? undefined : form.status,
    vehicle_type: form.vehicle_type === ALL_OPTION ? undefined : form.vehicle_type,
    online_only: form.online_only || undefined
  })
}
</script>

<template>
  <UCard>
    <UForm
      :state="form"
      class="grid gap-3 md:grid-cols-12"
      @submit="apply"
    >
      <UFormField
        label="Cari nama / telepon"
        class="md:col-span-4"
      >
        <UInput
          v-model="form.q"
          icon="i-lucide-search"
          placeholder="mis. Yohanes atau 0812"
          class="w-full"
        />
      </UFormField>

      <UFormField
        label="Status"
        class="md:col-span-3"
      >
        <USelect
          v-model="form.status"
          :items="statusOptions"
          class="w-full"
        />
      </UFormField>

      <UFormField
        label="Layanan"
        class="md:col-span-3"
      >
        <USelect
          v-model="form.vehicle_type"
          :items="vehicleOptions"
          class="w-full"
        />
      </UFormField>

      <div class="flex items-end gap-2 md:col-span-2">
        <UButton
          type="submit"
          icon="i-lucide-filter"
          label="Terapkan"
          :loading="loading"
          class="flex-1 justify-center"
        />
        <UButton
          color="neutral"
          variant="subtle"
          icon="i-lucide-rotate-ccw"
          aria-label="Reset filter"
          @click="emit('reset')"
        />
      </div>

      <UCheckbox
        v-model="form.online_only"
        label="Hanya driver online"
        class="md:col-span-12"
      />
    </UForm>
  </UCard>
</template>
