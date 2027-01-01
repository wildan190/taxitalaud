<script setup lang="ts">
/**
 * Jejak audit: seluruh tindakan admin beserta perubahan sebelum/sesudah.
 */
import type { AuditEntry } from '~/types/api'

definePageMeta({
  middleware: 'admin-auth',
  pageTitle: 'Audit',
  pageDescription: 'Riwayat tindakan administrator pada sistem'
})

/** Jumlah baris per halaman. */
const PAGE_SIZE = 50

const api = useApi()

const form = reactive({ entity: '', entity_id: '' })
const filters = ref<{ entity?: string, entity_id?: string }>({})
const offset = ref(0)

const { data, pending, error, refresh } = useAsyncData(
  'admin-audit',
  () => api.listAudit({ ...filters.value, limit: PAGE_SIZE, offset: offset.value }),
  { watch: [filters, offset], default: () => ({ items: [], total: 0 }) }
)

/** Baris tabel audit. */
const rows = computed<AuditEntry[]>(() => data.value?.items ?? [])
/** Total data untuk navigasi halaman. */
const total = computed(() => data.value?.total ?? 0)
const hasNext = computed(() => offset.value + PAGE_SIZE < total.value)
const hasPrev = computed(() => offset.value > 0)

/** Definisi kolom tabel audit. */
const columns = [
  { accessorKey: 'created_at', header: 'Waktu' },
  { accessorKey: 'actor_role', header: 'Aktor' },
  { accessorKey: 'action', header: 'Tindakan' },
  { accessorKey: 'entity', header: 'Entitas' },
  { accessorKey: 'ip', header: 'IP' },
  { id: 'actions', header: 'Aksi' }
]

const detailOpen = ref(false)
const selectedEntry = ref<AuditEntry | null>(null)

/** Payload sebelum/sesudah yang diformat agar mudah dibaca. */
const selectedPayload = computed(() => {
  const entry = selectedEntry.value
  if (!entry) return ''
  return JSON.stringify({ before: entry.before ?? null, after: entry.after ?? null }, null, 2)
})

/** Menerapkan filter lalu kembali ke halaman pertama. */
function apply() {
  filters.value = {
    entity: form.entity.trim() || undefined,
    entity_id: form.entity_id.trim() || undefined
  }
  offset.value = 0
}

/** Mengosongkan filter. */
function reset() {
  form.entity = ''
  form.entity_id = ''
  filters.value = {}
  offset.value = 0
}

/** Membuka rincian catatan audit. */
function openDetail(entry: AuditEntry) {
  selectedEntry.value = entry
  detailOpen.value = true
}
</script>

<template>
  <div class="space-y-6">
    <UCard>
      <UForm
        :state="form"
        class="grid gap-3 md:grid-cols-12"
        @submit="apply"
      >
        <UFormField
          label="Entitas"
          class="md:col-span-4"
        >
          <UInput
            v-model="form.entity"
            placeholder="mis. pricing, driver, geofence"
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="ID Entitas"
          class="md:col-span-5"
        >
          <UInput
            v-model="form.entity_id"
            placeholder="ID objek terkait"
            class="w-full"
          />
        </UFormField>

        <div class="flex items-end gap-2 md:col-span-3">
          <UButton
            type="submit"
            icon="i-lucide-filter"
            label="Terapkan"
            :loading="pending"
            class="flex-1 justify-center"
          />
          <UButton
            color="neutral"
            variant="subtle"
            icon="i-lucide-rotate-ccw"
            aria-label="Reset filter"
            @click="reset"
          />
        </div>
      </UForm>
    </UCard>

    <ErrorBanner
      v-if="error"
      :message="error.message"
    />

    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <template #header>
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <UIcon
              name="i-lucide-scroll-text"
              class="size-4 text-primary"
            />
            <span class="text-sm font-medium text-highlighted">Jejak Audit</span>
            <UBadge
              color="neutral"
              variant="subtle"
            >
              {{ total }}
            </UBadge>
          </div>
          <UButton
            color="neutral"
            variant="subtle"
            icon="i-lucide-refresh-cw"
            label="Muat Ulang"
            :loading="pending"
            @click="refresh()"
          />
        </div>
      </template>

      <UTable
        :data="rows"
        :columns="columns"
        :loading="pending && rows.length === 0"
        class="w-full"
      >
        <template #created_at-cell="{ row }">
          <span class="text-xs text-default tabular-nums">
            {{ formatDateTime(row.original.created_at) }}
          </span>
        </template>

        <template #actor_role-cell="{ row }">
          <div class="text-xs">
            <UBadge
              color="neutral"
              variant="subtle"
            >
              {{ row.original.actor_role || '-' }}
            </UBadge>
            <p class="mt-1 max-w-[140px] truncate text-dimmed">
              {{ row.original.actor_id || '-' }}
            </p>
          </div>
        </template>

        <template #action-cell="{ row }">
          <span class="text-sm text-default">{{ row.original.action }}</span>
        </template>

        <template #entity-cell="{ row }">
          <div class="text-xs">
            <p class="text-default">
              {{ row.original.entity }}
            </p>
            <p class="max-w-[160px] truncate text-dimmed">
              {{ row.original.entity_id || '-' }}
            </p>
          </div>
        </template>

        <template #ip-cell="{ row }">
          <span class="text-xs text-dimmed tabular-nums">{{ row.original.ip || '-' }}</span>
        </template>

        <template #actions-cell="{ row }">
          <div class="flex justify-end">
            <UButton
              color="neutral"
              variant="ghost"
              icon="i-lucide-code"
              aria-label="Lihat perubahan"
              @click.stop="openDetail(row.original)"
            />
          </div>
        </template>

        <template #empty>
          <EmptyState
            icon="i-lucide-scroll-text"
            title="Belum ada catatan audit"
            description="Tindakan administrator akan tercatat di sini secara otomatis."
          />
        </template>
      </UTable>

      <template #footer>
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs text-dimmed tabular-nums">
            Menampilkan {{ rows.length }} dari {{ total }} catatan
          </p>
          <div class="flex gap-2">
            <UButton
              color="neutral"
              variant="subtle"
              icon="i-lucide-chevron-left"
              label="Sebelumnya"
              :disabled="!hasPrev"
              @click="offset = Math.max(0, offset - PAGE_SIZE)"
            />
            <UButton
              color="neutral"
              variant="subtle"
              trailing-icon="i-lucide-chevron-right"
              label="Berikutnya"
              :disabled="!hasNext"
              @click="offset += PAGE_SIZE"
            />
          </div>
        </div>
      </template>
    </UCard>

    <UModal
      v-model:open="detailOpen"
      title="Rincian Perubahan"
    >
      <template #body>
        <div
          v-if="selectedEntry"
          class="space-y-3"
        >
          <div class="grid gap-2 text-sm sm:grid-cols-2">
            <div>
              <p class="text-xs text-dimmed">
                Tindakan
              </p>
              <p class="text-default">
                {{ selectedEntry.action }}
              </p>
            </div>
            <div>
              <p class="text-xs text-dimmed">
                Waktu
              </p>
              <p class="text-default">
                {{ formatDateTime(selectedEntry.created_at) }}
              </p>
            </div>
            <div>
              <p class="text-xs text-dimmed">
                Entitas
              </p>
              <p class="text-default">
                {{ selectedEntry.entity }} · {{ selectedEntry.entity_id || '-' }}
              </p>
            </div>
            <div>
              <p class="text-xs text-dimmed">
                Aktor
              </p>
              <p class="text-default">
                {{ selectedEntry.actor_role || '-' }} · {{ selectedEntry.actor_id || '-' }}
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
          @click="detailOpen = false"
        />
      </template>
    </UModal>
  </div>
</template>
