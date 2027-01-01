<script setup lang="ts">
/**
 * Pengumuman operasional: buat pengumuman baru dan telusuri riwayat publikasi.
 */
import type { Announcement, AnnouncementInput, AnnouncementAudience, AnnouncementSeverity } from '~/types/api'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Pengumuman',
  pageDescription: 'Kirim informasi operasional ke penumpang dan driver'
})

const api = useApi()
const toast = useToast()
const confirmDialog = useConfirm()

const { data, pending, error, refresh } = useAsyncData(
  'admin-announcements',
  () => api.listAnnouncements(),
  { default: () => ({ items: [] }) }
)

/** Daftar pengumuman terbaru di atas. */
const announcements = computed<Announcement[]>(() => {
  return [...(data.value?.items ?? [])].sort((a, b) => {
    const left = a.published_at ? Date.parse(a.published_at) : 0
    const right = b.published_at ? Date.parse(b.published_at) : 0
    return right - left
  })
})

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
    data.value = { items: [created, ...(data.value?.items ?? [])] }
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
  <div class="space-y-6">
    <div class="grid gap-4 lg:grid-cols-5">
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

      <div class="space-y-4 lg:col-span-3">
        <ErrorBanner
          v-if="error"
          :message="error.message"
        />

        <UCard :ui="{ body: 'p-0 sm:p-0' }">
          <template #header>
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <UIcon
                  name="i-lucide-list"
                  class="size-4 text-primary"
                />
                <span class="text-sm font-medium text-highlighted">Riwayat Pengumuman</span>
                <UBadge
                  color="neutral"
                  variant="subtle"
                >
                  {{ announcements.length }}
                </UBadge>
              </div>
              <UButton
                color="neutral"
                variant="subtle"
                icon="i-lucide-refresh-cw"
                label="Muat Ulang"
                :loading="pending"
                @click="refresh()"
              />
            </div>
          </template>

          <USkeleton
            v-if="pending && announcements.length === 0"
            class="m-4 h-32"
          />

          <ul
            v-else-if="announcements.length > 0"
            class="divide-y divide-default"
          >
            <li
              v-for="item in announcements"
              :key="item.id"
              class="px-4 py-3"
            >
              <div class="flex items-start justify-between gap-3">
                <p class="text-sm font-medium text-highlighted">
                  {{ item.title }}
                </p>
                <UBadge
                  :color="severityColor(item.severity)"
                  variant="subtle"
                >
                  {{ severityLabel(item.severity) }}
                </UBadge>
              </div>
              <p class="mt-1 whitespace-pre-line text-sm text-muted">
                {{ item.body }}
              </p>
              <div class="mt-2 flex items-center gap-3 text-xs text-dimmed">
                <span class="flex items-center gap-1">
                  <UIcon
                    name="i-lucide-users"
                    class="size-3.5"
                  />
                  {{ audienceLabel(item.audience) }}
                </span>
                <span class="flex items-center gap-1">
                  <UIcon
                    name="i-lucide-clock"
                    class="size-3.5"
                  />
                  {{ formatDateTime(item.published_at) }}
                </span>
                <UBadge
                  v-if="!item.active"
                  color="neutral"
                  variant="subtle"
                >
                  Nonaktif
                </UBadge>
              </div>
            </li>
          </ul>

          <EmptyState
            v-else
            icon="i-lucide-megaphone"
            title="Belum ada pengumuman"
            description="Pengumuman yang diterbitkan akan muncul di sini."
          />
        </UCard>
      </div>
    </div>
  </div>
</template>
