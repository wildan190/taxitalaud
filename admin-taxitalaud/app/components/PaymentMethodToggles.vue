<script setup lang="ts">
/**
 * Sakelar aktif/nonaktif metode pembayaran Tunai, Midtrans, dan Dompet.
 */
/** Status aktif metode Tunai. */
const cash = defineModel<boolean>('cash', { required: true })
/** Status aktif metode Midtrans. */
const midtrans = defineModel<boolean>('midtrans', { required: true })
/** Status aktif metode Dompet / Saldo. */
const wallet = defineModel<boolean>('wallet', { required: true })
</script>

<template>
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
        v-model="cash"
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
        v-model="midtrans"
        label="Aktif"
      />
    </div>

    <div class="flex items-center justify-between gap-3">
      <div class="flex items-center gap-2">
        <UIcon
          name="i-lucide-wallet"
          class="size-4 text-muted"
        />
        <div>
          <p class="text-sm font-medium text-highlighted">
            Dompet / Saldo
          </p>
          <p class="text-xs text-dimmed">
            Pembayaran memakai saldo dompet penumpang.
          </p>
        </div>
      </div>
      <USwitch
        v-model="wallet"
        label="Aktif"
      />
    </div>
  </div>
</template>
