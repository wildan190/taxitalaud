<script setup lang="ts">
/**
 * Isian kredensial Midtrans: Server Key, Client Key, Merchant ID, dan mode.
 */
import type { MidtransMode } from '~/types/api'

/** Kredensial Midtrans yang dikendalikan formulir induk. */
interface MidtransCredentials {
  server_key: string
  client_key: string
  merchant_id: string
  mode: MidtransMode
}

const credentials = defineModel<MidtransCredentials>({ required: true })

/** Pilihan lingkungan Midtrans. */
const modeOptions: { label: string, value: MidtransMode }[] = [
  { label: 'Sandbox (uji coba)', value: 'SANDBOX' },
  { label: 'Production (langsung)', value: 'PRODUCTION' }
]

/**
 * Awalan Server Key yang dipakai tiap lingkungan Midtrans. Kredensial hanya
 * berlaku pada lingkungan asalnya, jadi mode harus dipilih sesuai awalan kunci —
 * bila tidak, Midtrans menolak transaksi dengan 401.
 */
const SERVER_KEY_PREFIX: Record<MidtransMode, string> = {
  SANDBOX: 'SB-Mid-server-',
  PRODUCTION: 'Mid-server-'
}

/** Awalan Server Key yang diharapkan untuk mode terpilih. */
const expectedPrefix = computed(() => SERVER_KEY_PREFIX[credentials.value.mode])

/**
 * Menandai Server Key yang jelas milik lingkungan lain (mis. kunci sandbox
 * dengan mode Production). Nilai tak dikenal tidak ditandai agar tidak salah
 * tuduh pada format kunci yang belum kami kenali.
 */
const keyMismatch = computed(() => {
  const key = credentials.value.server_key.trim()
  if (!key) return false
  return Object.values(SERVER_KEY_PREFIX).some(prefix => key.startsWith(prefix))
    && !key.startsWith(SERVER_KEY_PREFIX[credentials.value.mode])
})

/** Salin perubahan kolom ke objek kredensial utuh agar terkirim ke induk. */
function patch(value: Partial<MidtransCredentials>) {
  credentials.value = { ...credentials.value, ...value }
}

/** Model dua arah tiap isian. */
const serverKey = computed({
  get: () => credentials.value.server_key,
  set: value => patch({ server_key: value })
})
const clientKey = computed({
  get: () => credentials.value.client_key,
  set: value => patch({ client_key: value })
})
const merchantId = computed({
  get: () => credentials.value.merchant_id,
  set: value => patch({ merchant_id: value })
})
const mode = computed({
  get: () => credentials.value.mode,
  set: value => patch({ mode: value })
})
</script>

<template>
  <div class="space-y-4 border-t border-default pt-4">
    <p class="text-sm font-medium text-highlighted">
      Kredensial Midtrans
    </p>

    <UFormField
      label="Server Key"
      name="midtrans_server_key"
      help="Kunci rahasia dari dashboard Midtrans. Awalannya harus cocok dengan mode: SB-Mid-server- (Sandbox) atau Mid-server- (Production)."
    >
      <UInput
        v-model="serverKey"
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
        v-model="clientKey"
        placeholder="SB-Mid-client-xxxxxxxxxxxx"
        class="w-full"
      />
    </UFormField>

    <UFormField
      label="Merchant ID"
      name="midtrans_merchant_id"
    >
      <UInput
        v-model="merchantId"
        placeholder="G123456789"
        class="w-full"
      />
    </UFormField>

    <UFormField
      label="Mode"
      name="midtrans_mode"
      :help="`Mode ini memakai Server Key dengan awalan ${expectedPrefix}.`"
    >
      <USelect
        v-model="mode"
        :items="modeOptions"
        class="w-full"
      />
    </UFormField>

    <UAlert
      v-if="keyMismatch"
      color="warning"
      variant="subtle"
      icon="i-lucide-triangle-alert"
      title="Server Key tidak cocok dengan mode"
      :description="`Kunci yang diisi tampaknya milik lingkungan lain. Untuk mode ini, gunakan Server Key berawalan ${expectedPrefix}.`"
    />
  </div>
</template>
