<script setup lang="ts">
/**
 * Konfigurasi pembayaran: aktifkan metode Tunai / Midtrans
 * dan simpan kredensial Midtrans yang dipakai aplikasi.
 */

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Pembayaran',
  pageDescription: 'Atur metode pembayaran dan kredensial Midtrans'
})

const api = useApi()

const { data, pending, error, refresh } = useAsyncData(
  'admin-payment',
  () => api.getPaymentSettings()
)
</script>

<template>
  <div class="space-y-6">
    <ErrorBanner
      v-if="error"
      :message="error.message"
    />

    <PaymentSettingsForm
      :settings="data ?? null"
      :loading="pending"
      @saved="data = $event"
      @refresh="refresh()"
    />
  </div>
</template>
