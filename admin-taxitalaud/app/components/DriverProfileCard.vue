<script setup lang="ts">
/**
 * Kartu profil ringkas driver untuk halaman detail.
 */
import type { Driver } from '~/types/api'

defineProps<{
  /** Profil driver. */
  driver: Driver
}>()
</script>

<template>
  <UCard>
    <div class="flex items-start gap-4">
      <UAvatar
        :alt="driver.full_name"
        size="lg"
      />
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-base font-semibold text-highlighted">
            {{ driver.full_name }}
          </h2>
          <StatusBadge
            :status="driver.status"
            type="driver"
          />
          <UBadge
            :color="driver.is_online ? 'success' : 'neutral'"
            variant="subtle"
          >
            {{ driver.is_online ? 'Online' : 'Offline' }}
          </UBadge>
        </div>
        <p class="mt-1 text-sm text-muted">
          {{ driver.phone || '-' }}
        </p>
      </div>
    </div>

    <dl class="mt-5 grid gap-4 sm:grid-cols-2">
      <div>
        <dt class="text-xs text-dimmed">
          Jenis layanan
        </dt>
        <dd class="text-sm text-default">
          {{ vehicleTypeLabel(driver.vehicle_type) }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-dimmed">
          Nomor polisi
        </dt>
        <dd class="text-sm text-default">
          {{ driver.vehicle_plate || '-' }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-dimmed">
          Merek / warna
        </dt>
        <dd class="text-sm text-default">
          {{ [driver.vehicle_brand, driver.vehicle_color].filter(Boolean).join(' · ') || '-' }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-dimmed">
          Nomor SIM
        </dt>
        <dd class="text-sm text-default">
          {{ driver.license_number || '-' }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-dimmed">
          Rating
        </dt>
        <dd class="flex items-center gap-1 text-sm tabular-nums text-default">
          <UIcon
            v-if="driver.rating"
            name="i-lucide-star"
            class="size-3.5 text-warning"
          />
          <span>{{ driver.rating ? driver.rating.toFixed(1) : '-' }}</span>
          <span class="text-xs text-dimmed">
            {{ driver.rating_count ? `dari ${driver.rating_count} penilaian` : 'belum ada penilaian' }}
          </span>
        </dd>
      </div>
      <div>
        <dt class="text-xs text-dimmed">
          Total trip
        </dt>
        <dd class="text-sm tabular-nums text-default">
          {{ driver.total_trips ?? 0 }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-dimmed">
          Lokasi terakhir
        </dt>
        <dd class="text-sm text-default">
          {{ formatCoordinate(driver.last_point?.lat, driver.last_point?.lng) }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-dimmed">
          Waktu lokasi
        </dt>
        <dd class="text-sm text-default">
          {{ formatDateTime(driver.last_location_at) }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-dimmed">
          Terdaftar
        </dt>
        <dd class="text-sm text-default">
          {{ formatDateTime(driver.created_at) }}
        </dd>
      </div>
    </dl>
  </UCard>
</template>
