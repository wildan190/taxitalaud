<script setup lang="ts">
/**
 * Konfigurasi pembayaran: aktifkan metode Tunai / Midtrans
 * dan simpan kredensial Midtrans yang dipakai aplikasi.
 */
import type { MidtransMode, PaymentSettings } from '~/types/api'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Pembayaran',
  pageDescription: 'Atur metode pembayaran dan kredensial Midtrans'
})

const api = useApi()
const toast = useToast()
const confirmDialog = useConfirm()

const { data, pending, error, refresh } = useAsyncData(
  'admin-payment',
  () => api.getPaymentSettings()
)

const form = reactive({
  cash_active: true,
  midtrans_active: false,
  midtrans_server_key: '',
  midtrans_client_key: '',
  midtrans_merchant_id: '',
  midtrans_mode: 'SANDBOX' as MidtransMode
})

const saving = ref(false)
const errorMessage = ref<string | null>(null)

/** Salin data server ke formulir. */
function syncForm(settings?: PaymentSettings | null) {
  if (!settings) return
  form.cash_active = settings.cash_active
  form.midtrans_active = settings.midtrans_active
  form.midtrans_server_key = settings.midtrans_server_key ?? ''
  form.midtrans_client_key = settings.midtrans_client_key ?? ''
  form.midtrans_merchant_id = settings.midtrans_merchant_id ?? ''
  form.midtrans_mode = settings.midtrans_mode
}

// Selaraskan formulir saat data server berubah (mis. setelah muat ulang).
watch(data, value => syncForm(value), { immediate: true })

/** Pilihan lingkungan Midtrans. */
const modeOptions: { label: string, value: MidtransMode }[] = [
  { label: 'Sandbox (uji coba)', value: 'SANDBOX' },
  { label: 'Production (langsung)', value: 'PRODUCTION' }
]

/** Metode yang aktif menurut formulir saat ini. */
const activeMethods = computed(() => {
  const methods: string[] = []
  if (form.cash_active) methods.push('Tunai')
  if (form.midtrans_active) methods.push('Midtrans')
  return methods
})

/** Apakah ada perubahan yang belum disimpan. */
const dirty = computed(() => {
  const current = data.value
  if (!current) return false
  return form.cash_active !== current.cash_active
    || form.midtrans_active !== current.midtrans_active
    || form.midtrans_server_key.trim() !== (current.midtrans_server_key ?? '')
    || form.midtrans_client_key.trim() !== (current.midtrans_client_key ?? '')
    || form.midtrans_merchant_id.trim() !== (current.midtrans_merchant_id ?? '')
    || form.midtrans_mode !== current.midtrans_mode
})

/** Validasi isian sebelum dikirim. */
function validate(): string | null {
  if (!form.cash_active && !form.midtrans_active) {
    return 'Minimal satu metode pembayaran harus aktif.'
  }
  if (form.midtrans_active) {
    if (form.midtrans_server_key.trim() === '') return 'Server Key Midtrans wajib diisi saat Midtrans aktif.'
    if (form.midtrans_client_key.trim() === '') return 'Client Key Midtrans wajib diisi saat Midtrans aktif.'
    if (form.midtrans_merchant_id.trim() === '') return 'Merchant ID Midtrans wajib diisi saat Midtrans aktif.'
  }
  return null
}

/** Menyimpan konfigurasi pembayaran ke server. */
async function save() {
  const validationError = validate()
  errorMessage.value = validationError
  if (validationError) return

  const approved = await confirmDialog.confirm({
    title: 'Simpan konfigurasi pembayaran?',
    text: 'Perubahan berlaku untuk pemesanan baru dari aplikasi penumpang.',
    confirmText: 'Simpan'
  })
  if (!approved) return

  saving.value = true
  try {
    const updated = await api.updatePaymentSettings({
      cash_active: form.cash_active,
      midtrans_active: form.midtrans_active,
      midtrans_server_key: form.midtrans_server_key.trim(),
      midtrans_client_key: form.midtrans_client_key.trim(),
      midtrans_merchant_id: form.midtrans_merchant_id.trim(),
      midtrans_mode: form.midtrans_mode
    })
    data.value = updated
    syncForm(updated)
    toast.add({
      title: 'Konfigurasi tersimpan',
      description: 'Pengaturan pembayaran berhasil diperbarui.',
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
</script>

<template>
  <div class="space-y-6">
    <UCard>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-sm text-muted">Metode aktif:</span>
          <UBadge
            v-for="method in activeMethods"
            :key="method"
            color="primary"
            variant="subtle"
          >
            {{ method }}
          </UBadge>
          <UBadge
            v-if="activeMethods.length === 0"
            color="error"
            variant="subtle"
          >
            Belum ada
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
    </UCard>

    <ErrorBanner
      v-if="error"
      :message="error.message"
    />

    <USkeleton
      v-if="pending && !data"
      class="h-64 w-full"
    />

    <UCard
      v-else
      :ui="{ body: 'space-y-6' }"
    >
      <template #header>
        <div class="flex items-center gap-2">
          <UIcon
            name="i-lucide-wallet"
            class="size-4 text-primary"
          />
          <span class="text-sm font-medium text-highlighted">Metode Pembayaran</span>
        </div>
      </template>

      <UForm
        :state="form"
        class="space-y-6"
        @submit="save"
      >
        <ErrorBanner
          v-if="errorMessage"
          :message="errorMessage"
        />

        <!-- Metode yang tersedia -->
        <div class="space-y-3">
          <div class="flex items-center justify-between gap-3">
            <div class="flex items-center gap-2">
              <UIcon
                name="i-lucide-banknote"
                class="size-4 text-muted"
              />
              <div>
                <p class="text-sm font-medium text-highlighted">
                  Tunai (Cash)
                </p>
                <p class="text-xs text-dimmed">
                  Pembayaran langsung ke driver.
                </p>
              </div>
            </div>
            <USwitch
              v-model="form.cash_active"
              label="Aktif"
            />
          </div>

          <div class="flex items-center justify-between gap-3">
            <div class="flex items-center gap-2">
              <UIcon
                name="i-lucide-credit-card"
                class="size-4 text-muted"
              />
              <div>
                <p class="text-sm font-medium text-highlighted">
                  Midtrans
                </p>
                <p class="text-xs text-dimmed">
                  Pembayaran online melalui Midtrans.
                </p>
              </div>
            </div>
            <USwitch
              v-model="form.midtrans_active"
              label="Aktif"
            />
          </div>
        </div>

        <!-- Kredensial Midtrans -->
        <div class="space-y-4 border-t border-default pt-4">
          <p class="text-sm font-medium text-highlighted">
            Kredensial Midtrans
          </p>

          <UFormField
            label="Server Key"
            name="midtrans_server_key"
            help="Kunci rahasia dari dashboard Midtrans (Server Key)."
          >
            <UInput
              v-model="form.midtrans_server_key"
              type="password"
              placeholder="SB-Mid-server-xxxxxxxxxxxx"
              class="w-full"
            />
          </UFormField>

          <UFormField
            label="Client Key"
            name="midtrans_client_key"
            help="Kunci publik dari dashboard Midtrans (Client Key)."
          >
            <UInput
              v-model="form.midtrans_client_key"
              placeholder="SB-Mid-client-xxxxxxxxxxxx"
              class="w-full"
            />
          </UFormField>

          <UFormField
            label="Merchant ID"
            name="midtrans_merchant_id"
          >
            <UInput
              v-model="form.midtrans_merchant_id"
              placeholder="G123456789"
              class="w-full"
            />
          </UFormField>

          <UFormField
            label="Mode"
            name="midtrans_mode"
          >
            <USelect
              v-model="form.midtrans_mode"
              :items="modeOptions"
              class="w-full"
            />
          </UFormField>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-3 border-t border-default pt-4">
          <p
            v-if="data?.updated_at"
            class="text-xs text-dimmed"
          >
            Diperbarui {{ formatDateTime(data.updated_at) }}
          </p>
          <span v-else />
          <UButton
            type="submit"
            icon="i-lucide-save"
            label="Simpan"
            :loading="saving"
            :disabled="!dirty"
          />
        </div>
      </UForm>
    </UCard>
  </div>
</template>
