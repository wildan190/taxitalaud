/**
 * Klien HTTP terketik untuk API Taxi Talaud.
 * - Menyisipkan header `Authorization: Bearer <access_token>` bila tersedia.
 * - Memparse amplop kesalahan standar menjadi `ApiRequestError`.
 * - Mencoba satu kali `auth/refresh` saat menerima HTTP 401 lalu mengulang sekali.
 */
import type {
  ActiveTripPoint,
  AdminUser,
  Announcement,
  AnnouncementInput,
  AuditResponse,
  CreateUserInput,
  Driver,
  DriverDetail,
  DriverFilters,
  DriverPage,
  Geofence,
  GeofenceInput,
  HealthResponse,
  ItemsResponse,
  PaymentSettings,
  PaymentSettingsInput,
  Poi,
  PoiFilters,
  PoiInput,
  PoiPage,
  Pricing,
  PricingInput,
  ReadyResponse,
  TopUpFilters,
  TopUpPage,
  TripFilters,
  TripPage,
  TripRoute,
  TripStats,
  VerifyDriverInput,
  Voucher,
  VoucherFilters,
  VoucherInput,
  VoucherPage
} from '~/types/api'

/** Opsi permintaan internal. */
interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  body?: unknown
  query?: Record<string, unknown>
  headers?: Record<string, string>
}

/** Menghapus nilai query kosong/undefined. */
function cleanQuery(query?: Record<string, unknown>): Record<string, string> | undefined {
  if (!query) return undefined
  const result: Record<string, string> = {}
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === null || value === '') continue
    result[key] = String(value)
  }
  return Object.keys(result).length > 0 ? result : undefined
}

/**
 * Komposabel klien API admin.
 */
export function useApi() {
  const config = useRuntimeConfig()
  const baseURL = config.public.apiBase as string
  const auth = useAuth()
  // Ditangkap saat setup: handler `useAsyncData` dijalankan tanpa konteks Nuxt,
  // sehingga `useNuxtApp()`/`navigateTo()` di dalamnya akan gagal bila dipanggil
  // langsung. `nuxtApp` ini dipakai untuk masuk kembali ke konteks tersebut.
  const nuxtApp = useNuxtApp()

  /**
   * Menjalankan permintaan HTTP dengan penanganan 401 satu kali.
   */
  async function request<T>(path: string, options: RequestOptions = {}, allowRetry = true): Promise<T> {
    const headers: Record<string, string> = {
      ...auth.authHeaders(),
      ...(options.headers ?? {})
    }

    try {
      return await $fetch<T>(path, {
        baseURL,
        method: options.method ?? 'GET',
        body: options.body as Record<string, unknown> | undefined,
        query: cleanQuery(options.query),
        headers
      })
    } catch (error) {
      const apiError = toApiRequestError(error)

      if (apiError.status === 401 && allowRetry && auth.refreshToken.value) {
        const refreshed = await auth.refresh()
        if (refreshed) {
          return request<T>(path, options, false)
        }

        // Sesi tidak dapat dipulihkan (refresh token juga kedaluwarsa). Saat SSR,
        // `auth.refresh()` sudah menghapus cookie sesi pada respons ini. Bila
        // halaman tetap dirender, klien tak lagi memiliki cookie sehingga
        // middleware mengalihkan ke /login — memicu "Hydration ... contains
        // mismatches" karena DOM klien (login) berbeda dari HTML SSR (dashboard).
        // Alihkan dari sisi server agar keduanya berakhir di halaman login.
        if (import.meta.server) {
          await nuxtApp.runWithContext(() => navigateTo('/login'))
        }
      }

      throw apiError
    }
  }

  return {
    // --- Kesehatan ---------------------------------------------------------
    /** `GET /healthz` */
    health: () => request<HealthResponse>('/healthz'),
    /** `GET /readyz` */
    ready: () => request<ReadyResponse>('/readyz'),

    // --- Statistik ---------------------------------------------------------
    /** `GET /api/v1/admin/stats` */
    getStats: () => request<TripStats>('/api/v1/admin/stats'),

    // --- Geofence publik ---------------------------------------------------
    /** `GET /api/v1/geofence/talaud` */
    publicGeofence: () => request<Geofence>('/api/v1/geofence/talaud'),

    // --- Driver ------------------------------------------------------------
    /** `GET /api/v1/admin/drivers` */
    listDrivers: (filters: DriverFilters = {}) =>
      request<DriverPage>('/api/v1/admin/drivers', { query: { ...filters } }),
    /** `GET /api/v1/admin/drivers/{driverId}` */
    getDriver: (driverId: string) =>
      request<DriverDetail>(`/api/v1/admin/drivers/${driverId}`),
    /** `POST /api/v1/admin/drivers/{driverId}/verify` */
    verifyDriver: (driverId: string, input: VerifyDriverInput) =>
      request<Driver>(`/api/v1/admin/drivers/${driverId}/verify`, { method: 'POST', body: input }),

    // --- Pengguna ----------------------------------------------------------
    /** `POST /api/v1/admin/users` */
    createUser: (input: CreateUserInput) =>
      request<AdminUser>('/api/v1/admin/users', { method: 'POST', body: input }),

    // --- Tarif -------------------------------------------------------------
    /** `GET /api/v1/admin/pricing` */
    getPricing: () => request<ItemsResponse<Pricing>>('/api/v1/admin/pricing'),
    /** `PUT /api/v1/admin/pricing` */
    updatePricing: (input: PricingInput) =>
      request<Pricing>('/api/v1/admin/pricing', { method: 'PUT', body: input }),

    // --- Pembayaran --------------------------------------------------------
    /** `GET /api/v1/admin/payment` */
    getPaymentSettings: () => request<PaymentSettings>('/api/v1/admin/payment'),
    /** `PUT /api/v1/admin/payment` */
    updatePaymentSettings: (input: PaymentSettingsInput) =>
      request<PaymentSettings>('/api/v1/admin/payment', { method: 'PUT', body: input }),

    // --- Top-up saldo dompet ------------------------------------------------
    /** `GET /api/v1/admin/topups` */
    listTopUps: (filters: TopUpFilters = {}) =>
      request<TopUpPage>('/api/v1/admin/topups', { query: { ...filters } }),

    // --- Geofence admin ----------------------------------------------------
    /** `GET /api/v1/admin/geofence` */
    getGeofence: () => request<Geofence>('/api/v1/admin/geofence'),
    /** `PUT /api/v1/admin/geofence` */
    updateGeofence: (input: GeofenceInput) =>
      request<Geofence>('/api/v1/admin/geofence', { method: 'PUT', body: input }),

    // --- Monitoring & trip -------------------------------------------------
    /** `GET /api/v1/admin/monitoring/trips` */
    getMonitoringTrips: (limit = 50, island?: string) =>
      request<ItemsResponse<ActiveTripPoint>>('/api/v1/admin/monitoring/trips', { query: { limit, island } }),
    /** `GET /api/v1/admin/trips` */
    listTrips: (filters: TripFilters = {}) =>
      request<TripPage>('/api/v1/admin/trips', { query: { ...filters } }),
    /** `GET /api/v1/trips/{tripId}/route` */
    getTripRoute: (tripId: string) =>
      request<TripRoute>(`/api/v1/trips/${tripId}/route`),

    // --- Titik penting (POI) ----------------------------------------------
    /** `GET /api/v1/admin/pois` */
    listPois: (filters: PoiFilters = {}) =>
      request<PoiPage>('/api/v1/admin/pois', { query: { ...filters } }),
    /** `POST /api/v1/admin/pois` */
    createPoi: (input: PoiInput) =>
      request<Poi>('/api/v1/admin/pois', { method: 'POST', body: input }),
    /** `PUT /api/v1/admin/pois/{poiId}` */
    updatePoi: (poiId: string, input: PoiInput) =>
      request<Poi>(`/api/v1/admin/pois/${poiId}`, { method: 'PUT', body: input }),
    /** `DELETE /api/v1/admin/pois/{poiId}` */
    deletePoi: (poiId: string) =>
      request<undefined>(`/api/v1/admin/pois/${poiId}`, { method: 'DELETE' }),

    // --- Voucher ------------------------------------------------------------
    /** `GET /api/v1/admin/vouchers` */
    listVouchers: (filters: VoucherFilters = {}) =>
      request<VoucherPage>('/api/v1/admin/vouchers', { query: { ...filters } }),
    /** `POST /api/v1/admin/vouchers` */
    createVoucher: (input: VoucherInput) =>
      request<Voucher>('/api/v1/admin/vouchers', { method: 'POST', body: input }),
    /** `PUT /api/v1/admin/vouchers/{voucherId}` */
    updateVoucher: (voucherId: string, input: VoucherInput) =>
      request<Voucher>(`/api/v1/admin/vouchers/${voucherId}`, { method: 'PUT', body: input }),
    /** `DELETE /api/v1/admin/vouchers/{voucherId}` */
    deleteVoucher: (voucherId: string) =>
      request<undefined>(`/api/v1/admin/vouchers/${voucherId}`, { method: 'DELETE' }),

    // --- Audit -------------------------------------------------------------
    /** `GET /api/v1/admin/audit` */
    listAudit: (params: { limit?: number, offset?: number, entity?: string, entity_id?: string } = {}) =>
      request<AuditResponse>('/api/v1/admin/audit', { query: { ...params } }),

    // --- Pengumuman --------------------------------------------------------
    /** `GET /api/v1/admin/announcements` */
    listAnnouncements: () => request<ItemsResponse<Announcement>>('/api/v1/admin/announcements'),
    /** `POST /api/v1/admin/announcements` */
    createAnnouncement: (input: AnnouncementInput) =>
      request<Announcement>('/api/v1/admin/announcements', { method: 'POST', body: input })
  }
}
