<script setup lang="ts">
/**
 * Dialog tambah/ubah voucher.
 * Dipakai untuk membuat voucher baru maupun menyunting voucher yang sudah ada.
 * Hanya admin yang dapat mengakses halaman ini.
 */
import type { DiscountType, Voucher, VoucherInput } from '~/types/api'

/** Pengendali buka/tutup dialog dari halaman induk. */
const open = defineModel<boolean>('open', { required: true })

/** Voucher yang sedang disunting; `null` berarti mode tambah. */
const props = defineProps<{
  voucher?: Voucher | null
}>()

const emit = defineEmits<{
  /** Dikirim setelah voucher berhasil dibuat/diubah. */
  saved: [voucher: Voucher]
}>()

const api = useApi()
const toast = useToast()

/** Pilihan jenis diskon. */
const typeOptions: { label: string, value: DiscountType }[] = [
  { label: 'Persen (%)', value: 'PERCENT' },
  { label: 'Nominal (Rp)', value: 'AMOUNT' }
]

interface VoucherForm {
  code: string
  description: string
  discount_type: DiscountType
  discount_value: number
  max_discount: number
  min_fare: number
  quota: number
  starts_at: string
  ends_at: string
  active: boolean
}

const form = reactive<VoucherForm>({
  code: '',
  description: '',
  discount_type: 'PERCENT',
  discount_value: 10,
  max_discount: 0,
  min_fare: 0,
  quota: 0,
  starts_at: '',
  ends_at: '',
  active: true
})

const submitting = ref(false)
const errorMessage = ref<string | null>(null)

/** Apakah dialog sedang dalam mode ubah. */
const isEdit = computed(() => Boolean(props.voucher?.id))
/** Diskon persen tidak butuh batas potongan nominal. */
const isPercent = computed(() => form.discount_type === 'PERCENT')

/** Mengubah ISO menjadi nilai untuk input `datetime-local` (waktu lokal). */
function toLocalInput(value?: string | null): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const offset = date.getTimezoneOffset() * 60_000
  return new Date(date.getTime() - offset).toISOString().slice(0, 16)
}

/** Mengubah nilai `datetime-local` menjadi ISO UTC. */
function toISOString(value: string): string | null {
  if (!value) return null
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return null
  return date.toISOString()
}

// Setel ulang formulir setiap kali dialog dibuka.
watch(open, (value) => {
  if (!value) return
  const source = props.voucher
  Object.assign(form, {
    code: source?.code ?? '',
    description: source?.description ?? '',
    discount_type: source?.discount_type ?? 'PERCENT',
    discount_value: source?.discount_value ?? 10,
    max_discount: source?.max_discount ?? 0,
    min_fare: source?.min_fare ?? 0,
    quota: source?.quota ?? 0,
    starts_at: toLocalInput(source?.starts_at),
    ends_at: toLocalInput(source?.ends_at),
    active: source?.active ?? true
  })
  errorMessage.value = null
})

/** Validasi ringan sebelum dikirim ke server. */
function validate(): string | null {
  if (form.code.trim().length < 3) return 'Kode voucher minimal 3 karakter.'
  if (!Number.isFinite(form.discount_value) || form.discount_value <= 0) return 'Nilai diskon harus lebih besar dari nol.'
  if (isPercent.value && form.discount_value > 100) return 'Diskon persen tidak boleh lebih dari 100%.'
  if (form.max_discount < 0 || form.min_fare < 0 || form.quota < 0) return 'Batas potongan, tarif minimum, dan kuota tidak boleh negatif.'
  if (form.starts_at && form.ends_at && new Date(form.ends_at) < new Date(form.starts_at)) {
    return 'Masa berakhir harus setelah masa mulai.'
  }
  return null
}

/** Mengirim permintaan pembuatan/perubahan voucher. */
async function submit() {
  const validationError = validate()
  errorMessage.value = validationError
  if (validationError) return

  const payload: VoucherInput = {
    code: form.code.trim().toUpperCase(),
    description: form.description.trim(),
    discount_type: form.discount_type,
    discount_value: form.discount_value,
    max_discount: isPercent.value ? form.max_discount : 0,
    min_fare: form.min_fare,
    quota: form.quota,
    starts_at: toISOString(form.starts_at),
    ends_at: toISOString(form.ends_at),
    active: form.active
  }

  submitting.value = true
  try {
    const saved = props.voucher?.id
      ? await api.updateVoucher(props.voucher.id, payload)
      : await api.createVoucher(payload)
    toast.add({
      title: isEdit.value ? 'Voucher diperbarui' : 'Voucher ditambahkan',
      description: `Kode ${saved.code} tersimpan di daftar voucher.`,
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
    :title="isEdit ? 'Ubah Voucher' : 'Tambah Voucher'"
    description="Voucher diskon yang dapat dipakai penumpang saat memesan."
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
            label="Kode"
            name="code"
            required
          >
            <UInput
              v-model="form.code"
              class="w-full font-mono uppercase"
              placeholder="mis. HEMAT20"
            />
          </UFormField>

          <UFormField
            label="Deskripsi"
            name="description"
          >
            <UInput
              v-model="form.description"
              class="w-full"
              placeholder="mis. Diskon awal tahun"
            />
          </UFormField>

          <UFormField
            label="Jenis diskon"
            name="discount_type"
            required
          >
            <USelect
              v-model="form.discount_type"
              :items="typeOptions"
              class="w-full"
            />
          </UFormField>

          <UFormField
            :label="isPercent ? 'Besar diskon (%)' : 'Besar diskon (Rp)'"
            name="discount_value"
            required
          >
            <UInput
              v-model.number="form.discount_value"
              type="number"
              min="1"
              class="w-full"
              placeholder="mis. 20"
            />
          </UFormField>

          <UFormField
            v-if="isPercent"
            label="Batas potongan (Rp)"
            name="max_discount"
            hint="0 = tanpa batas"
          >
            <UInput
              v-model.number="form.max_discount"
              type="number"
              min="0"
              class="w-full"
              placeholder="mis. 20000"
            />
          </UFormField>

          <UFormField
            label="Tarif minimum (Rp)"
            name="min_fare"
            hint="0 = tanpa syarat"
          >
            <UInput
              v-model.number="form.min_fare"
              type="number"
              min="0"
              class="w-full"
              placeholder="mis. 15000"
            />
          </UFormField>

          <UFormField
            label="Kuota pemakaian"
            name="quota"
            hint="0 = tanpa batas"
          >
            <UInput
              v-model.number="form.quota"
              type="number"
              min="0"
              class="w-full"
              placeholder="mis. 100"
            />
          </UFormField>
        </div>

        <USeparator label="Masa berlaku" />

        <div class="grid gap-3 sm:grid-cols-2">
          <UFormField
            label="Mulai berlaku"
            name="starts_at"
            hint="Kosong = langsung berlaku"
          >
            <UInput
              v-model="form.starts_at"
              type="datetime-local"
              class="w-full"
            />
          </UFormField>

          <UFormField
            label="Berakhir"
            name="ends_at"
            hint="Kosong = tanpa batas"
          >
            <UInput
              v-model="form.ends_at"
              type="datetime-local"
              class="w-full"
            />
          </UFormField>
        </div>

        <UFormField
          label="Aktif"
          name="active"
        >
          <USwitch v-model="form.active" />
        </UFormField>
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
          :label="isEdit ? 'Simpan perubahan' : 'Tambah Voucher'"
          :loading="submitting"
          @click="submit"
        />
      </div>
    </template>
  </UModal>
</template>
