<script setup lang="ts">
/**
 * Kartu editor tarif untuk satu jenis layanan.
 * Menampilkan formulir lokal dan hanya memanggil API saat disimpan.
 */
import type { Pricing } from '~/types/api'

const props = defineProps<{
  /** Konfigurasi tarif dari server. */
  pricing: Pricing
}>()

const emit = defineEmits<{
  /** Dikirim setelah tarif tersimpan di server. */
  saved: [pricing: Pricing]
}>()

const api = useApi()
const toast = useToast()
const confirmDialog = useConfirm()

const form = reactive({
  base_fare: props.pricing.base_fare,
  per_km: props.pricing.per_km,
  per_minute: props.pricing.per_minute,
  minimum_fare: props.pricing.minimum_fare,
  surge_multiplier: props.pricing.surge_multiplier,
  cancel_fee: props.pricing.cancel_fee,
  active: props.pricing.active
})

const saving = ref(false)
const errorMessage = ref<string | null>(null)

// Selaraskan formulir bila data server berubah (mis. setelah muat ulang).
watch(() => props.pricing, (value) => {
  form.base_fare = value.base_fare
  form.per_km = value.per_km
  form.per_minute = value.per_minute
  form.minimum_fare = value.minimum_fare
  form.surge_multiplier = value.surge_multiplier
  form.cancel_fee = value.cancel_fee
  form.active = value.active
}, { deep: true })

/** Apakah ada perubahan yang belum disimpan. */
const dirty = computed(() => (
  form.base_fare !== props.pricing.base_fare
  || form.per_km !== props.pricing.per_km
  || form.per_minute !== props.pricing.per_minute
  || form.minimum_fare !== props.pricing.minimum_fare
  || form.surge_multiplier !== props.pricing.surge_multiplier
  || form.cancel_fee !== props.pricing.cancel_fee
  || form.active !== props.pricing.active
))

/** Validasi nilai tarif sebelum dikirim. */
function validate(): string | null {
  const amounts = [form.base_fare, form.per_km, form.per_minute, form.minimum_fare, form.cancel_fee]
  if (amounts.some(value => !Number.isFinite(value) || value < 0)) {
    return 'Nilai tarif tidak boleh negatif.'
  }
  if (!Number.isFinite(form.surge_multiplier) || form.surge_multiplier < 1) {
    return 'Pengali tarif (surge) minimal 1.0.'
  }
  if (form.minimum_fare < form.base_fare) {
    return 'Tarif minimum tidak boleh lebih kecil dari tarif dasar.'
  }
  return null
}

/** Menyimpan perubahan tarif ke server. */
async function save() {
  const validationError = validate()
  errorMessage.value = validationError
  if (validationError) return

  const approved = await confirmDialog.confirm({
    title: `Simpan tarif ${vehicleTypeLabel(props.pricing.vehicle_type)}?`,
    text: 'Perubahan tarif langsung berlaku untuk estimasi dan pemesanan baru.',
    confirmText: 'Simpan tarif'
  })
  if (!approved) return

  saving.value = true
  try {
    const updated = await api.updatePricing({
      vehicle_type: props.pricing.vehicle_type,
      base_fare: form.base_fare,
      per_km: form.per_km,
      per_minute: form.per_minute,
      minimum_fare: form.minimum_fare,
      surge_multiplier: form.surge_multiplier,
      cancel_fee: form.cancel_fee,
      active: form.active
    })
    toast.add({
      title: 'Tarif tersimpan',
      description: `Tarif ${vehicleTypeLabel(updated.vehicle_type)} berhasil diperbarui.`,
      color: 'success',
      icon: 'i-lucide-circle-check'
    })
    emit('saved', updated)
  } catch (error) {
    const apiError = toApiRequestError(error)
    errorMessage.value = errorCodeMessage(apiError.code) ?? apiError.message
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <UCard>
    <template #header>
      <div class="flex items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <UIcon
            :name="pricing.vehicle_type === 'TAXI' ? 'i-lucide-car-taxi-front' : 'i-lucide-bike'"
            class="size-4 text-primary"
          />
          <span class="text-sm font-medium text-highlighted">
            {{ vehicleTypeLabel(pricing.vehicle_type) }}
          </span>
          <UBadge
            :color="pricing.active ? 'success' : 'neutral'"
            variant="subtle"
          >
            {{ pricing.active ? 'Aktif' : 'Nonaktif' }}
          </UBadge>
        </div>
        <span class="text-xs text-dimmed tabular-nums">
          Diperbarui {{ formatDateTime(pricing.updated_at) }}
        </span>
      </div>
    </template>

    <UForm
      :state="form"
      class="space-y-4"
      @submit="save"
    >
      <ErrorBanner
        v-if="errorMessage"
        :message="errorMessage"
      />

      <div class="grid gap-3 sm:grid-cols-2">
        <UFormField
          label="Tarif dasar"
          name="base_fare"
          required
        >
          <UInput
            v-model.number="form.base_fare"
            type="number"
            min="0"
            class="w-full"
          >
            <template #trailing>
              <span class="text-xs text-dimmed">Rp</span>
            </template>
          </UInput>
        </UFormField>

        <UFormField
          label="Tarif per kilometer"
          name="per_km"
          required
        >
          <UInput
            v-model.number="form.per_km"
            type="number"
            min="0"
            class="w-full"
          >
            <template #trailing>
              <span class="text-xs text-dimmed">Rp/km</span>
            </template>
          </UInput>
        </UFormField>

        <UFormField
          label="Tarif per menit"
          name="per_minute"
        >
          <UInput
            v-model.number="form.per_minute"
            type="number"
            min="0"
            class="w-full"
          >
            <template #trailing>
              <span class="text-xs text-dimmed">Rp/menit</span>
            </template>
          </UInput>
        </UFormField>

        <UFormField
          label="Tarif minimum"
          name="minimum_fare"
          required
        >
          <UInput
            v-model.number="form.minimum_fare"
            type="number"
            min="0"
            class="w-full"
          >
            <template #trailing>
              <span class="text-xs text-dimmed">Rp</span>
            </template>
          </UInput>
        </UFormField>

        <UFormField
          label="Pengali tarif (surge)"
          name="surge_multiplier"
          hint="1.0 = tanpa tambahan"
        >
          <UInput
            v-model.number="form.surge_multiplier"
            type="number"
            step="0.1"
            min="1"
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="Biaya pembatalan"
          name="cancel_fee"
        >
          <UInput
            v-model.number="form.cancel_fee"
            type="number"
            min="0"
            class="w-full"
          >
            <template #trailing>
              <span class="text-xs text-dimmed">Rp</span>
            </template>
          </UInput>
        </UFormField>
      </div>

      <USwitch
        v-model="form.active"
        label="Layanan aktif dan dapat dipesan"
      />

      <div class="flex items-center justify-between gap-2">
        <p class="text-xs text-dimmed">
          {{ dirty ? 'Ada perubahan yang belum disimpan.' : 'Tidak ada perubahan.' }}
        </p>
        <UButton
          type="submit"
          icon="i-lucide-save"
          label="Simpan Tarif"
          :loading="saving"
          :disabled="!dirty"
        />
      </div>
    </UForm>
  </UCard>
</template>
