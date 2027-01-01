<script setup lang="ts">
/**
 * Kartu formulir pembuatan pengumuman operasional.
 */
import type { Announcement, AnnouncementInput, AnnouncementAudience, AnnouncementSeverity } from '~/types/api'

const emit = defineEmits<{
  /** Dikirim setelah pengumuman berhasil diterbitkan. */
  created: [created: Announcement]
}>()

const api = useApi()
const toast = useToast()
const confirmDialog = useConfirm()

const form = reactive<Required<AnnouncementInput>>({
  title: '',
  body: '',
  audience: 'ALL',
  severity: 'INFO'
})

const creating = ref(false)
const errorMessage = ref<string | null>(null)

/** Pilihan penerima pengumuman. */
const audienceOptions: { label: string, value: AnnouncementAudience }[] = [
  { label: 'Semua pengguna', value: 'ALL' },
  { label: 'Penumpang', value: 'PASSENGER' },
  { label: 'Driver', value: 'DRIVER' }
]

/** Pilihan tingkat kepentingan. */
const severityOptions: { label: string, value: AnnouncementSeverity }[] = [
  { label: 'Informasi', value: 'INFO' },
  { label: 'Peringatan', value: 'WARNING' },
  { label: 'Kritis', value: 'CRITICAL' }
]

/** Validasi isian sebelum dikirim. */
function validate(): string | null {
  if (form.title.trim().length < 3) return 'Judul pengumuman minimal 3 karakter.'
  if (form.body.trim().length < 5) return 'Isi pengumuman minimal 5 karakter.'
  return null
}

/** Menerbitkan pengumuman baru. */
async function publish() {
  const validationError = validate()
  errorMessage.value = validationError
  if (validationError) return

  const approved = await confirmDialog.confirm({
    title: 'Terbitkan pengumuman?',
    text: `Pengumuman akan langsung tampil untuk ${audienceLabel(form.audience).toLowerCase()}.`,
    confirmText: 'Terbitkan'
  })
  if (!approved) return

  creating.value = true
  try {
    const created = await api.createAnnouncement({
      title: form.title.trim(),
      body: form.body.trim(),
      audience: form.audience,
      severity: form.severity
    })
    emit('created', created)
    form.title = ''
    form.body = ''
    form.audience = 'ALL'
    form.severity = 'INFO'
    toast.add({
      title: 'Pengumuman diterbitkan',
      description: 'Pengumuman berhasil dikirim.',
      color: 'success',
      icon: 'i-lucide-circle-check'
    })
  } catch (err) {
    const apiError = toApiRequestError(err)
    errorMessage.value = errorCodeMessage(apiError.code) ?? apiError.message
  } finally {
    creating.value = false
  }
}
</script>

<template>
  <UCard
    class="lg:col-span-2"
    :ui="{ body: 'space-y-4' }"
  >
    <template #header>
      <div class="flex items-center gap-2">
        <UIcon
          name="i-lucide-megaphone"
          class="size-4 text-primary"
        />
        <span class="text-sm font-medium text-highlighted">Buat Pengumuman</span>
      </div>
    </template>

    <UForm
      :state="form"
      class="space-y-4"
      @submit="publish"
    >
      <ErrorBanner
        v-if="errorMessage"
        :message="errorMessage"
      />

      <UFormField
        label="Judul"
        name="title"
        required
      >
        <UInput
          v-model="form.title"
          placeholder="mis. Gangguan layanan sementara"
          class="w-full"
        />
      </UFormField>

      <UFormField
        label="Isi"
        name="body"
        required
      >
        <UTextarea
          v-model="form.body"
          :rows="4"
          placeholder="Tulis detail pengumuman..."
          class="w-full"
        />
      </UFormField>

      <div class="grid gap-3 sm:grid-cols-2">
        <UFormField
          label="Penerima"
          name="audience"
        >
          <USelect
            v-model="form.audience"
            :items="audienceOptions"
            class="w-full"
          />
        </UFormField>
        <UFormField
          label="Tingkat"
          name="severity"
        >
          <USelect
            v-model="form.severity"
            :items="severityOptions"
            class="w-full"
          />
        </UFormField>
      </div>

      <UButton
        type="submit"
        icon="i-lucide-send"
        label="Terbitkan"
        block
        class="justify-center"
        :loading="creating"
      />
    </UForm>
  </UCard>
</template>
