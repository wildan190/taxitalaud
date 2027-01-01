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
      help="Kunci rahasia dari dashboard Midtrans (Server Key)."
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
    >
      <USelect
        v-model="mode"
        :items="modeOptions"
        class="w-full"
      />
    </UFormField>
  </div>
</template>
