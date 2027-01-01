<script setup lang="ts">
/**
 * Modal rincian satu catatan audit: metadata tindakan dan payload sebelum/sesudah.
 */
import type { AuditEntry } from '~/types/api'

/** Pengendali buka/tutup modal dari halaman induk. */
const open = defineModel<boolean>('open', { required: true })

const props = defineProps<{
  /** Catatan audit yang ditampilkan. */
  entry: AuditEntry | null
}>()

/** Payload sebelum/sesudah yang diformat agar mudah dibaca. */
const selectedPayload = computed(() => {
  const entry = props.entry
  if (!entry) return ''
  return JSON.stringify({ before: entry.before ?? null, after: entry.after ?? null }, null, 2)
})
</script>

<template>
  <UModal
    v-model:open="open"
    title="Rincian Perubahan"
  >
    <template #body>
      <div
        v-if="entry"
        class="space-y-3"
      >
        <div class="grid gap-2 text-sm sm:grid-cols-2">
          <div>
            <p class="text-xs text-dimmed">
              Tindakan
            </p>
            <p class="text-default">
              {{ entry.action }}
            </p>
          </div>
          <div>
            <p class="text-xs text-dimmed">
              Waktu
            </p>
            <p class="text-default">
              {{ formatDateTime(entry.created_at) }}
            </p>
          </div>
          <div>
            <p class="text-xs text-dimmed">
              Entitas
            </p>
            <p class="text-default">
              {{ entry.entity }} · {{ entry.entity_id || '-' }}
            </p>
          </div>
          <div>
            <p class="text-xs text-dimmed">
              Aktor
            </p>
            <p class="text-default">
              {{ entry.actor_role || '-' }} · {{ entry.actor_id || '-' }}
            </p>
          </div>
        </div>
        <div>
          <p class="mb-1 text-xs text-dimmed">
            Perubahan (sebelum / sesudah)
          </p>
          <pre class="max-h-72 overflow-auto rounded-xl border border-default bg-elevated/40 p-3 text-xs text-default">{{ selectedPayload }}</pre>
        </div>
      </div>
    </template>
    <template #footer>
      <UButton
        color="neutral"
        variant="subtle"
        label="Tutup"
        @click="open = false"
      />
    </template>
  </UModal>
</template>
