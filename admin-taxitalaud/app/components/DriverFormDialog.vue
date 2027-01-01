<script setup lang="ts">
/**
 * Dialog pembuatan akun driver baru oleh admin.
 */
import type { AdminUser, CreateUserInput, VehicleType } from '~/types/api'

/** Pengendali buka/tutup dialog dari halaman induk. */
const open = defineModel<boolean>('open', { required: true })

const emit = defineEmits<{
  /** Dikirim setelah akun driver berhasil dibuat. */
  created: [user: AdminUser]
}>()

const api = useApi()
const toast = useToast()

/** Pilihan jenis layanan. */
const vehicleOptions: { label: string, value: VehicleType }[] = [
  { label: 'Taksi', value: 'TAXI' },
  { label: 'Ojek', value: 'OJEK' }
]

const form = reactive({
  full_name: '',
  email: '',
  phone: '',
  password: '',
  license_number: '',
  vehicle_type: 'TAXI' as VehicleType,
  vehicle_plate: '',
  vehicle_brand: '',
  vehicle_color: ''
})

const submitting = ref(false)
const errorMessage = ref<string | null>(null)

// Setel ulang formulir setiap kali dialog dibuka.
watch(open, (value) => {
  if (!value) return
  Object.assign(form, {
    full_name: '',
    email: '',
    phone: '',
    password: '',
    license_number: '',
    vehicle_type: 'TAXI' as VehicleType,
    vehicle_plate: '',
    vehicle_brand: '',
    vehicle_color: ''
  })
  errorMessage.value = null
})

/** Validasi ringan sebelum dikirim ke server. */
function validate(): string | null {
  if (form.full_name.trim().length < 3) return 'Nama lengkap minimal 3 karakter.'
  if (!form.email.trim() && !form.phone.trim()) return 'Isi minimal salah satu: email atau telepon.'
  if (form.password.length < 8) return 'Kata sandi minimal 8 karakter.'
  if (!form.vehicle_plate.trim()) return 'Nomor polisi kendaraan wajib diisi.'
  return null
}

/** Mengirim permintaan pembuatan akun driver. */
async function submit() {
  const validationError = validate()
  errorMessage.value = validationError
  if (validationError) return

  submitting.value = true
  try {
    const payload: CreateUserInput = {
      full_name: form.full_name.trim(),
      email: form.email.trim() || undefined,
      phone: form.phone.trim() || undefined,
      password: form.password,
      roles: ['DRIVER'],
      driver: {
        license_number: form.license_number.trim() || undefined,
        vehicle_type: form.vehicle_type,
        vehicle_plate: form.vehicle_plate.trim(),
        vehicle_brand: form.vehicle_brand.trim() || undefined,
        vehicle_color: form.vehicle_color.trim() || undefined
      }
    }
    const created = await api.createUser(payload)
    toast.add({
      title: 'Akun driver dibuat',
      description: `${created.full_name} menunggu verifikasi dokumen.`,
      color: 'success',
      icon: 'i-lucide-user-plus'
    })
    emit('created', created)
    open.value = false
  } catch (error) {
    const apiError = toApiRequestError(error)
    errorMessage.value = errorCodeMessage(apiError.code) ?? apiError.message
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <UModal
    v-model:open="open"
    title="Tambah akun driver"
    description="Akun dibuat dengan status PENDING sampai dokumen diverifikasi."
    :ui="{ content: 'sm:max-w-2xl' }"
  >
    <template #body>
      <UForm
        :state="form"
        class="space-y-5"
        @submit="submit"
      >
        <ErrorBanner
          v-if="errorMessage"
          :message="errorMessage"
        />

        <div class="grid gap-3 sm:grid-cols-2">
          <UFormField
            label="Nama lengkap"
            name="full_name"
            required
          >
            <UInput
              v-model="form.full_name"
              class="w-full"
              placeholder="mis. Yohanes Lumenta"
            />
          </UFormField>

          <UFormField
            label="Kata sandi awal"
            name="password"
            required
          >
            <UInput
              v-model="form.password"
              type="password"
              autocomplete="new-password"
              class="w-full"
              placeholder="minimal 8 karakter"
            />
          </UFormField>

          <UFormField
            label="Email"
            name="email"
          >
            <UInput
              v-model="form.email"
              type="email"
              autocomplete="off"
              class="w-full"
              placeholder="driver@taxitalaud.test"
            />
          </UFormField>

          <UFormField
            label="Telepon"
            name="phone"
          >
            <UInput
              v-model="form.phone"
              type="tel"
              autocomplete="off"
              class="w-full"
              placeholder="08xxxxxxxxxx"
            />
          </UFormField>
        </div>

        <USeparator label="Data kendaraan" />

        <div class="grid gap-3 sm:grid-cols-2">
          <UFormField
            label="Jenis layanan"
            name="vehicle_type"
            required
          >
            <USelect
              v-model="form.vehicle_type"
              :items="vehicleOptions"
              class="w-full"
            />
          </UFormField>

          <UFormField
            label="Nomor polisi"
            name="vehicle_plate"
            required
          >
            <UInput
              v-model="form.vehicle_plate"
              class="w-full"
              placeholder="mis. DB 1234 AB"
            />
          </UFormField>

          <UFormField
            label="Nomor SIM"
            name="license_number"
          >
            <UInput
              v-model="form.license_number"
              class="w-full"
              placeholder="mis. 1234-5678-901234"
            />
          </UFormField>

          <UFormField
            label="Merek / model"
            name="vehicle_brand"
          >
            <UInput
              v-model="form.vehicle_brand"
              class="w-full"
              placeholder="mis. Toyota Avanza"
            />
          </UFormField>

          <UFormField
            label="Warna"
            name="vehicle_color"
          >
            <UInput
              v-model="form.vehicle_color"
              class="w-full"
              placeholder="mis. Silver"
            />
          </UFormField>
        </div>
      </UForm>
    </template>

    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton
          color="neutral"
          variant="subtle"
          label="Batal"
          @click="open = false"
        />
        <UButton
          icon="i-lucide-user-plus"
          label="Buat akun"
          :loading="submitting"
          @click="submit"
        />
      </div>
    </template>
  </UModal>
</template>
