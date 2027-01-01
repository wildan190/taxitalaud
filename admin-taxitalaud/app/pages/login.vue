<script setup lang="ts">
// Halaman login admin.
definePageMeta({
  layout: 'blank',
  middleware: 'guest'
})

const auth = useAuth()
const config = useRuntimeConfig()

const form = reactive({
  login: '',
  password: ''
})
const loading = ref(false)
const errorMessage = ref<string | null>(null)
const errorCode = ref<string | null>(null)

// Isi awal kredensial demo hanya pada mode pengembangan.
onMounted(() => {
  if (import.meta.dev) {
    form.login = String(config.public.demoAdminLogin ?? '')
    form.password = String(config.public.demoAdminPassword ?? '')
  }
})

/** Mengirim formulir login dan menangani kesalahan. */
async function submit() {
  loading.value = true
  errorMessage.value = null
  errorCode.value = null
  try {
    await auth.login({ login: form.login, password: form.password })
    await navigateTo('/')
  } catch (error) {
    const apiError = toApiRequestError(error)
    errorCode.value = apiError.code ?? null
    errorMessage.value = (apiError.code === 'UNAUTHORIZED' || apiError.status === 401)
      ? 'Email/telepon atau kata sandi salah.'
      : apiError.message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="w-full max-w-sm">
    <div class="mb-6 flex flex-col items-center gap-2">
      <UIcon
        name="i-lucide-car-taxi-front"
        class="size-10 text-primary"
      />
      <h1 class="text-xl font-semibold text-highlighted">
        Panel Admin Taxi Talaud
      </h1>
      <p class="text-sm text-muted text-center">
        Masuk untuk mengelola driver, tarif, dan operasional.
      </p>
    </div>

    <UCard>
      <UForm
        :state="form"
        class="space-y-4"
        @submit="submit"
      >
        <ErrorBanner
          :message="errorMessage"
          :code="errorCode"
        />

        <UFormField
          label="Email atau telepon"
          name="login"
          required
        >
          <UInput
            v-model="form.login"
            type="text"
            autocomplete="username"
            placeholder="admin@taxitalaud.test"
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="Kata sandi"
          name="password"
          required
        >
          <UInput
            v-model="form.password"
            type="password"
            autocomplete="current-password"
            placeholder="••••••••"
            class="w-full"
          />
        </UFormField>

        <UButton
          type="submit"
          block
          :loading="loading"
          :disabled="!form.login || !form.password"
          label="Masuk"
        />
      </UForm>
    </UCard>

    <p class="mt-4 text-center text-xs text-dimmed">
      Akun admin harus dibuat lebih dulu (lihat README).
    </p>
  </div>
</template>
