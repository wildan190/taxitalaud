<script setup lang="ts">
/**
 * Bilah filter riwayat trip.
 * Nilai hanya dikirim ke server saat tombol "Terapkan" ditekan atau Enter.
 */
import type { TripFilters, TripStatus, VehicleType } from '~/types/api'

/** Offset zona waktu WITA (Kepulauan Talaud). */
const TALAUD_UTC_OFFSET = '+08:00'

/**
 * Penanda opsi "semua" pada dropdown filter.
 * reka-ui menolak `value` berupa string kosong, sehingga dipakai penanda
 * khusus yang dikonversi menjadi `undefined` saat dikirim ke API.
 */
const ALL_OPTION = '__semua__'

/** Nilai filter status: salah satu status trip atau penanda "semua". */
type StatusFilter = TripStatus | typeof ALL_OPTION
/** Nilai filter layanan: salah satu jenis layanan atau penanda "semua". */
type VehicleFilter = VehicleType | typeof ALL_OPTION

const props = defineProps<{
  /** Filter yang sedang aktif di halaman induk. */
  modelValue: TripFilters
  /** Status pemuatan agar tombol menampilkan indikator. */
  loading?: boolean
}>()

const emit = defineEmits<{
  /** Filter baru yang siap dipakai. */
  apply: [value: TripFilters]
  /** Permintaan mengosongkan filter. */
  reset: []
}>()

/** Pilihan status trip. */
const statusOptions: { label: string, value: StatusFilter }[] = [
  { label: 'Semua status', value: ALL_OPTION },
  { label: 'Diminta', value: 'REQUESTED' },
  { label: 'Driver Ditugaskan', value: 'DRIVER_ASSIGNED' },
  { label: 'Driver Menuju Lokasi', value: 'DRIVER_ARRIVING' },
  { label: 'Dalam Perjalanan', value: 'IN_PROGRESS' },
  { label: 'Selesai', value: 'COMPLETED' },
  { label: 'Dibatalkan', value: 'CANCELLED' }
]

/** Pilihan jenis layanan. */
const vehicleOptions: { label: string, value: VehicleFilter }[] = [
  { label: 'Semua layanan', value: ALL_OPTION },
  { label: 'Taksi', value: 'TAXI' },
  { label: 'Ojek', value: 'OJEK' }
]

/** Rentang tanggal tersimpan dalam format `YYYY-MM-DD` dari input. */
const form = reactive({
  status: ALL_OPTION as StatusFilter,
  vehicle_type: ALL_OPTION as VehicleFilter,
  from: '',
  to: ''
})

// Sinkronkan kembali bila filter induk berubah dari luar (mis. setelah reset).
watch(() => props.modelValue, (value) => {
  form.status = (value.status ?? ALL_OPTION) as StatusFilter
  form.vehicle_type = (value.vehicle_type ?? ALL_OPTION) as VehicleFilter
  form.from = value.from ? value.from.slice(0, 10) : ''
  form.to = value.to ? value.to.slice(0, 10) : ''
}, { deep: true })

/** Mengubah tanggal lokal menjadi stempel waktu RFC3339 pada zona WITA. */
function toRfc3339(date: string, endOfDay: boolean): string | undefined {
  if (!date) return undefined
  return `${date}T${endOfDay ? '23:59:59' : '00:00:00'}${TALAUD_UTC_OFFSET}`
}

/** Mengirim filter terbaru ke halaman induk. */
function apply() {
  emit('apply', {
    status: form.status === ALL_OPTION ? undefined : form.status,
    vehicle_type: form.vehicle_type === ALL_OPTION ? undefined : form.vehicle_type,
    from: toRfc3339(form.from, false),
    to: toRfc3339(form.to, true)
  })
}

/** Mengosongkan seluruh filter. */
function reset() {
  emit('reset')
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
        class="md:col-span-2"
      >
        <USelect
          v-model="form.vehicle_type"
          :items="vehicleOptions"
          class="w-full"
        />
      </UFormField>

      <UFormField
        label="Dari tanggal"
        class="md:col-span-2"
      >
        <UInput
          v-model="form.from"
          type="date"
          class="w-full"
        />
      </UFormField>

      <UFormField
        label="Sampai tanggal"
        class="md:col-span-2"
      >
        <UInput
          v-model="form.to"
          type="date"
          class="w-full"
        />
      </UFormField>

      <div class="flex items-end gap-2 md:col-span-3">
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
          @click="reset"
        />
      </div>
    </UForm>
  </UCard>
</template>
