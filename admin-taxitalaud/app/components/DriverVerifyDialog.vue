<script setup lang="ts">
/**
 * Dialog verifikasi driver: setujui, tolak, atau tangguhkan.
 */
import type { Driver, DriverStatus } from '~/types/api'

/** Pengendali buka/tutup dialog dari halaman induk. */
const open = defineModel<boolean>('open', { required: true })

const props = defineProps<{
  /** Driver yang sedang diverifikasi. */
  driver: Driver | null
}>()

const emit = defineEmits<{
  /** Dikirim setelah status berhasil diperbarui di server. */
  verified: [driver: Driver]
}>()

const api = useApi()
const toast = useToast()

/** Pilihan status yang boleh ditetapkan admin. */
const statusOptions: { label: string, value: DriverStatus }[] = [
  { label: 'Setujui (APPROVED)', value: 'APPROVED' },
  { label: 'Tolak (REJECTED)', value: 'REJECTED' },
  { label: 'Tangguhkan (SUSPENDED)', value: 'SUSPENDED' }
]

const form = reactive<{ status: DriverStatus, note: string }>({
  status: 'APPROVED',
  note: ''
})

const submitting = ref(false)
const errorMessage = ref<string | null>(null)

// Setel ulang formulir setiap kali dialog dibuka.
watch(open, (value) => {
  if (!value) return
  form.status = props.driver?.status === 'APPROVED' ? 'SUSPENDED' : 'APPROVED'
  form.note = ''
  errorMessage.value = null
})

/** Menyimpan perubahan status verifikasi. */
async function submit() {
  if (!props.driver) return
  submitting.value = true
  errorMessage.value = null
  try {
    const updated = await api.verifyDriver(props.driver.user_id, {
      status: form.status,
      note: form.note.trim() || undefined
    })
    toast.add({
      title: 'Status driver diperbarui',
      description: `${props.driver.full_name} kini berstatus ${driverStatusLabel(form.status)}.`,
      color: 'success',
      icon: 'i-lucide-circle-check'
    })
    emit('verified', updated)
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
    :title="driver ? `Verifikasi ${driver.full_name}` : 'Verifikasi driver'"
    description="Perubahan berlaku langsung pada akun driver terkait dan tercatat di audit log."
  >
    <template #body>
      <UForm
        :state="form"
        class="space-y-4"
        @submit="submit"
      >
        <ErrorBanner
          v-if="errorMessage"
          :message="errorMessage"
        />

        <UFormField
          label="Status baru"
          name="status"
          required
        >
          <USelect
            v-model="form.status"
            :items="statusOptions"
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="Catatan"
          name="note"
          hint="Opsional, mis. alasan penolakan."
        >
          <UTextarea
            v-model="form.note"
            :rows="3"
            placeholder="mis. Foto STNK tidak terbaca"
            class="w-full"
          />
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
          label="Simpan status"
          :loading="submitting"
          :disabled="!driver"
          @click="submit"
        />
      </div>
    </template>
  </UModal>
</template>
