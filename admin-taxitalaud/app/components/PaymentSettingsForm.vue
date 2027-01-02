<script setup lang="ts">
/**
 * Formulir konfigurasi pembayaran: kartu ringkasan metode aktif dan
 * kartu pengaturan Tunai / Midtrans beserta kredensialnya.
 */
import type { MidtransMode, PaymentSettings } from '~/types/api'

const props = defineProps<{
  /** Konfigurasi pembayaran dari server. */
  settings: PaymentSettings | null
  /** Status pemuatan agar tombol menampilkan indikator. */
  loading?: boolean
}>()

const emit = defineEmits<{
  /** Konfigurasi terbaru setelah berhasil disimpan. */
  saved: [settings: PaymentSettings]
  /** Permintaan memuat ulang konfigurasi dari server. */
  refresh: []
}>()

const api = useApi()
const toast = useToast()
const confirmDialog = useConfirm()

const form = reactive({
  cash_active: true,
  midtrans_active: false,
  wallet_active: false,
  midtrans_server_key: '',
  midtrans_client_key: '',
  midtrans_merchant_id: '',
  midtrans_mode: 'SANDBOX' as MidtransMode
})

const saving = ref(false)
const errorMessage = ref<string | null>(null)

/** Jembatan objek kredensial untuk komponen isian Midtrans. */
const midtransCredentials = computed({
  get: () => ({
    server_key: form.midtrans_server_key,
    client_key: form.midtrans_client_key,
    merchant_id: form.midtrans_merchant_id,
    mode: form.midtrans_mode
  }),
  set: (value) => {
    form.midtrans_server_key = value.server_key
    form.midtrans_client_key = value.client_key
    form.midtrans_merchant_id = value.merchant_id
    form.midtrans_mode = value.mode
  }
})

/** Salin data server ke formulir. */
function syncForm(settings?: PaymentSettings | null) {
  if (!settings) return
  form.cash_active = settings.cash_active
  form.midtrans_active = settings.midtrans_active
  form.wallet_active = settings.wallet_active
  form.midtrans_server_key = settings.midtrans_server_key ?? ''
  form.midtrans_client_key = settings.midtrans_client_key ?? ''
  form.midtrans_merchant_id = settings.midtrans_merchant_id ?? ''
  form.midtrans_mode = settings.midtrans_mode
}

// Selaraskan formulir saat data server berubah (mis. setelah muat ulang).
watch(() => props.settings, value => syncForm(value), { immediate: true })

/** Metode yang aktif menurut formulir saat ini. */
const activeMethods = computed(() => {
  const methods: string[] = []
  if (form.cash_active) methods.push('Tunai')
  if (form.midtrans_active) methods.push('Midtrans')
  if (form.wallet_active) methods.push('Dompet')
  return methods
})

/** Apakah ada perubahan yang belum disimpan. */
const dirty = computed(() => {
  const current = props.settings
  if (!current) return false
  return form.cash_active !== current.cash_active
    || form.midtrans_active !== current.midtrans_active
    || form.wallet_active !== current.wallet_active
    || form.midtrans_server_key.trim() !== (current.midtrans_server_key ?? '')
    || form.midtrans_client_key.trim() !== (current.midtrans_client_key ?? '')
    || form.midtrans_merchant_id.trim() !== (current.midtrans_merchant_id ?? '')
    || form.midtrans_mode !== current.midtrans_mode
})

/** Validasi isian sebelum dikirim. */
function validate(): string | null {
  if (!form.cash_active && !form.midtrans_active && !form.wallet_active) {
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
      wallet_active: form.wallet_active,
      midtrans_server_key: form.midtrans_server_key.trim(),
      midtrans_client_key: form.midtrans_client_key.trim(),
      midtrans_merchant_id: form.midtrans_merchant_id.trim(),
      midtrans_mode: form.midtrans_mode
    })
    emit('saved', updated)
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
          :loading="loading"
          @click="emit('refresh')"
        />
      </div>
    </UCard>

    <USkeleton
      v-if="loading && !settings"
      class="h-64 w-full"
    />

    <UCard
      v-if="settings"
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
        <PaymentMethodToggles
          v-model:cash="form.cash_active"
          v-model:midtrans="form.midtrans_active"
          v-model:wallet="form.wallet_active"
        />

        <!-- Kredensial Midtrans -->
        <MidtransCredentialsFields v-model="midtransCredentials" />

        <div class="flex flex-wrap items-center justify-between gap-3 border-t border-default pt-4">
          <p
            v-if="settings?.updated_at"
            class="text-xs text-dimmed"
          >
            Diperbarui {{ formatDateTime(settings?.updated_at) }}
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
