<script setup lang="ts">
/**
 * Kartu daftar dokumen verifikasi driver.
 */
import type { DriverDocument, DriverDocumentType } from '~/types/api'

defineProps<{
  /** Dokumen verifikasi driver. */
  documents: DriverDocument[]
}>()

/** Label Bahasa Indonesia untuk jenis dokumen. */
function documentLabel(type: DriverDocumentType | string): string {
  switch (type) {
    case 'SIM':
      return 'Surat Izin Mengemudi'
    case 'STNK':
      return 'STNK Kendaraan'
    case 'KTP':
      return 'Kartu Tanda Penduduk'
    case 'SKCK':
      return 'Surat Keterangan Catatan Kepolisian'
    case 'FOTO_KENDARAAN':
      return 'Foto Kendaraan'
    case 'SELFIE':
      return 'Foto Diri'
    default:
      return String(type)
  }
}
</script>

<template>
  <UCard :ui="{ body: 'p-0 sm:p-0' }">
    <template #header>
      <div class="flex items-center gap-2">
        <UIcon
          name="i-lucide-file-check"
          class="size-4 text-primary"
        />
        <span class="text-sm font-medium text-highlighted">Dokumen Verifikasi</span>
        <UBadge
          color="neutral"
          variant="subtle"
        >
          {{ documents.length }}
        </UBadge>
      </div>
    </template>

    <ul
      v-if="documents.length > 0"
      class="divide-y divide-default"
    >
      <li
        v-for="document in documents"
        :key="document.id"
        class="flex flex-wrap items-center justify-between gap-3 px-4 py-3"
      >
        <div class="min-w-0">
          <p class="text-sm font-medium text-highlighted">
            {{ documentLabel(document.doc_type) }}
          </p>
          <p class="text-xs text-dimmed">
            Diunggah {{ formatDateTime(document.created_at) }}
          </p>
          <p
            v-if="document.note"
            class="mt-1 text-xs text-muted"
          >
            Catatan: {{ document.note }}
          </p>
        </div>
        <div class="flex items-center gap-2">
          <StatusBadge
            :status="document.status"
            type="driver"
          />
          <UButton
            :to="document.file_url"
            target="_blank"
            rel="noopener"
            color="neutral"
            variant="subtle"
            icon="i-lucide-external-link"
            label="Buka berkas"
          />
        </div>
      </li>
    </ul>

    <EmptyState
      v-else
      icon="i-lucide-file-x"
      title="Belum ada dokumen"
      description="Driver belum mengunggah dokumen verifikasi."
    />
  </UCard>
</template>
