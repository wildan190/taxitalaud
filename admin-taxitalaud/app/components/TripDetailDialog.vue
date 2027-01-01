<script setup lang="ts">
/**
 * Dialog rincian satu trip: peserta, rute, rincian tarif, dan linimasa status.
 */
import type { Trip } from '~/types/api'

/** Pengendali buka/tutup dialog dari halaman induk. */
const open = defineModel<boolean>('open', { required: true })

const props = defineProps<{
  /** Trip yang ditampilkan. */
  trip: Trip | null
}>()

/** Baris rincian tarif dari kutipan trip. */
const quoteRows = computed(() => {
  const quote = props.trip?.quote
  if (!quote) return []
  return [
    { label: 'Tarif dasar', value: quote.base_fare },
    { label: 'Jarak', value: quote.distance_fare },
    { label: 'Waktu', value: quote.time_fare },
    { label: 'Biaya tambahan (surge)', value: quote.surge_amount },
    { label: 'Penyesuaian tarif minimum', value: quote.minimum_top_up }
  ].filter(row => typeof row.value === 'number' && row.value > 0)
})

/** Nilai penilaian penumpang (1–5) bila perjalanan sudah dinilai. */
const rating = computed(() => props.trip?.rating ?? null)

/** Linimasa perubahan status trip. */
const timeline = computed(() => {
  const trip = props.trip
  if (!trip) return []
  return [
    { label: 'Diminta', at: trip.requested_at },
    { label: 'Driver ditugaskan', at: trip.assigned_at },
    { label: 'Driver menuju lokasi', at: trip.arriving_at },
    { label: 'Perjalanan dimulai', at: trip.started_at },
    { label: 'Selesai', at: trip.completed_at },
    { label: 'Dibatalkan', at: trip.cancelled_at }
  ].filter(item => Boolean(item.at))
})
</script>

<template>
  <UModal
    v-model:open="open"
    title="Rincian Trip"
    :description="trip ? `ID ${trip.id}` : undefined"
    :ui="{ content: 'sm:max-w-3xl' }"
  >
    <template #body>
      <div
        v-if="trip"
        class="space-y-5"
      >
        <div class="flex flex-wrap items-center gap-2">
          <StatusBadge :status="trip.status" />
          <UBadge
            color="neutral"
            variant="subtle"
          >
            {{ vehicleTypeLabel(trip.vehicle_type) }}
          </UBadge>
          <span class="text-xs text-dimmed">{{ formatDateTime(trip.requested_at) }}</span>
        </div>

        <div class="grid gap-3 sm:grid-cols-2">
          <div class="rounded-2xl border border-default p-3">
            <p class="text-xs text-dimmed">
              Penumpang
            </p>
            <p class="text-sm font-medium text-highlighted">
              {{ trip.passenger_name || '-' }}
            </p>
          </div>
          <div class="rounded-2xl border border-default p-3">
            <p class="text-xs text-dimmed">
              Driver
            </p>
            <p class="text-sm font-medium text-highlighted">
              {{ trip.driver_name || 'Belum ditugaskan' }}
            </p>
            <p
              v-if="trip.driver_phone"
              class="text-xs text-muted"
            >
              {{ trip.driver_phone }}
              <span v-if="trip.driver_plate"> · {{ trip.driver_plate }}</span>
            </p>
          </div>
          <div class="rounded-2xl border border-default p-3">
            <p class="text-xs text-dimmed">
              Titik jemput
            </p>
            <p class="text-sm text-default">
              {{ trip.pickup_address || '-' }}
            </p>
            <p class="text-xs text-dimmed tabular-nums">
              {{ formatCoordinate(trip.pickup?.lat, trip.pickup?.lng) }}
            </p>
          </div>
          <div class="rounded-2xl border border-default p-3">
            <p class="text-xs text-dimmed">
              Titik tujuan
            </p>
            <p class="text-sm text-default">
              {{ trip.dropoff_address || '-' }}
            </p>
            <p class="text-xs text-dimmed tabular-nums">
              {{ formatCoordinate(trip.dropoff?.lat, trip.dropoff?.lng) }}
            </p>
          </div>
        </div>

        <dl class="grid gap-4 sm:grid-cols-4">
          <div>
            <dt class="text-xs text-dimmed">
              Jarak
            </dt>
            <dd class="text-sm tabular-nums text-default">
              {{ trip.distance_km ? `${trip.distance_km.toFixed(2)} km` : '-' }}
            </dd>
          </div>
          <div>
            <dt class="text-xs text-dimmed">
              Durasi
            </dt>
            <dd class="text-sm tabular-nums text-default">
              {{ trip.duration_min ? `${Math.round(trip.duration_min)} menit` : '-' }}
            </dd>
          </div>
          <div>
            <dt class="text-xs text-dimmed">
              Total tarif
            </dt>
            <dd class="text-sm">
              <CurrencyText :value="trip.fare_idr" />
            </dd>
          </div>
          <div>
            <dt class="text-xs text-dimmed">
              Pembayaran
            </dt>
            <dd class="flex items-center gap-1 text-sm text-default">
              <UIcon
                :name="paymentMethodIcon(trip.payment_method)"
                class="size-4 text-muted"
              />
              {{ paymentMethodLabel(trip.payment_method) }}
            </dd>
          </div>
        </dl>

        <div v-if="quoteRows.length > 0">
          <p class="mb-2 text-xs font-medium text-highlighted">
            Rincian tarif
          </p>
          <ul class="divide-y divide-default rounded-2xl border border-default">
            <li
              v-for="row in quoteRows"
              :key="row.label"
              class="flex items-center justify-between px-3 py-2"
            >
              <span class="text-xs text-muted">{{ row.label }}</span>
              <CurrencyText :value="row.value" />
            </li>
          </ul>
        </div>

        <div v-if="rating">
          <p class="mb-2 text-xs font-medium text-highlighted">
            Penilaian penumpang
          </p>
          <div class="rounded-2xl border border-default p-3">
            <div class="flex items-center gap-1">
              <UIcon
                v-for="star in 5"
                :key="star"
                name="i-lucide-star"
                class="size-4"
                :class="star <= rating ? 'text-warning' : 'text-dimmed'"
              />
              <span class="ml-1 text-sm font-medium text-highlighted tabular-nums">{{ rating }}/5</span>
            </div>
            <p
              v-if="trip?.rating_comment"
              class="mt-2 text-sm text-muted"
            >
              “{{ trip.rating_comment }}”
            </p>
            <p
              v-else
              class="mt-2 text-xs text-dimmed"
            >
              Tanpa komentar.
            </p>
          </div>
        </div>

        <div v-if="timeline.length > 0">
          <p class="mb-2 text-xs font-medium text-highlighted">
            Linimasa
          </p>
          <ul class="space-y-2">
            <li
              v-for="item in timeline"
              :key="item.label"
              class="flex items-center justify-between gap-2 text-xs"
            >
              <span class="text-muted">{{ item.label }}</span>
              <span class="text-dimmed tabular-nums">{{ formatDateTime(item.at) }}</span>
            </li>
          </ul>
        </div>

        <UAlert
          v-if="trip.cancel_reason"
          color="error"
          variant="subtle"
          icon="i-lucide-circle-x"
          title="Trip dibatalkan"
          :description="trip.cancel_reason"
        />
      </div>

      <EmptyState
        v-else
        icon="i-lucide-route"
        title="Trip tidak dipilih"
      />
    </template>

    <template #footer>
      <div class="flex w-full justify-end">
        <UButton
          color="neutral"
          variant="subtle"
          label="Tutup"
          @click="open = false"
        />
      </div>
    </template>
  </UModal>
</template>
