<script setup lang="ts">
/** Satu titik dalam editor polygon. */
interface EditorPoint {
  lat: number
  lng: number
}

/** Jumlah titik minimum yang sah untuk sebuah polygon. */
const MIN_POINTS = 3

/** Cincin polygon yang sedang disunting. */
const rings = defineModel<EditorPoint[][]>({ required: true })

/** Menambah cincin polygon baru. */
function addRing() {
  rings.value.push([{ lat: 0, lng: 0 }, { lat: 0, lng: 0 }, { lat: 0, lng: 0 }])
}

/** Menghapus cincin polygon. */
function removeRing(index: number) {
  rings.value.splice(index, 1)
}

/** Menambah titik ke cincin. */
function addPoint(ring: EditorPoint[]) {
  const last = ring[ring.length - 1] ?? { lat: 0, lng: 0 }
  ring.push({ lat: last.lat, lng: last.lng })
}

/** Menghapus titik dari cincin. */
function removePoint(ring: EditorPoint[], index: number) {
  ring.splice(index, 1)
}
</script>

<template>
  <UCard :ui="{ body: 'max-h-[520px] space-y-4 overflow-y-auto' }">
    <template #header>
      <div class="flex items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <UIcon
            name="i-lucide-pentagon"
            class="size-4 text-primary"
          />
          <span class="text-sm font-medium text-highlighted">Polygon Batas</span>
        </div>
        <UButton
          size="xs"
          color="neutral"
          variant="subtle"
          icon="i-lucide-plus"
          label="Tambah"
          @click="addRing"
        />
      </div>
    </template>

    <div v-if="rings.length === 0">
      <EmptyState
        icon="i-lucide-pentagon"
        title="Belum ada polygon"
        description="Tambahkan polygon untuk menandai batas wilayah layanan."
      >
        <UButton
          class="mt-2"
          size="sm"
          icon="i-lucide-plus"
          label="Tambah Polygon"
          @click="addRing"
        />
      </EmptyState>
    </div>

    <div
      v-for="(ring, ringIndex) in rings"
      :key="ringIndex"
      class="space-y-2 rounded-xl border border-default p-3"
    >
      <div class="flex items-center justify-between gap-2">
        <span class="text-xs font-medium text-highlighted">Polygon {{ ringIndex + 1 }}</span>
        <div class="flex items-center gap-1">
          <UBadge
            :color="ring.length < MIN_POINTS ? 'error' : 'neutral'"
            variant="subtle"
          >
            {{ ring.length }} titik
          </UBadge>
          <UButton
            size="xs"
            color="error"
            variant="ghost"
            icon="i-lucide-trash-2"
            aria-label="Hapus polygon"
            @click="removeRing(ringIndex)"
          />
        </div>
      </div>

      <div class="max-h-56 space-y-1.5 overflow-y-auto pr-1">
        <div
          v-for="(point, pointIndex) in ring"
          :key="pointIndex"
          class="flex items-center gap-1.5"
        >
          <UInput
            v-model.number="point.lat"
            type="number"
            step="0.000001"
            placeholder="Lat"
            class="flex-1"
          >
            <template #leading>
              <span class="text-[10px] text-dimmed">Lat</span>
            </template>
          </UInput>
          <UInput
            v-model.number="point.lng"
            type="number"
            step="0.000001"
            placeholder="Lng"
            class="flex-1"
          >
            <template #leading>
              <span class="text-[10px] text-dimmed">Lng</span>
            </template>
          </UInput>
          <UButton
            size="xs"
            color="neutral"
            variant="ghost"
            icon="i-lucide-x"
            :disabled="ring.length <= MIN_POINTS"
            aria-label="Hapus titik"
            @click="removePoint(ring, pointIndex)"
          />
        </div>
      </div>

      <UButton
        size="xs"
        color="neutral"
        variant="subtle"
        icon="i-lucide-plus"
        label="Tambah Titik"
        block
        @click="addPoint(ring)"
      />
    </div>
  </UCard>
</template>
