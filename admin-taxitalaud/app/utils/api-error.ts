/**
 * Kesalahan permintaan API yang telah diparse dari amplop kesalahan standar
 * `{ code, message, details, request_id }`.
 */
export interface ApiRequestErrorOptions {
  status?: number
  code?: string
  details?: Record<string, unknown>
  requestId?: string
}

/** Representasi kesalahan API yang ramah UI. */
export class ApiRequestError extends Error {
  /** Status HTTP. */
  readonly status?: number
  /** Kode kesalahan dari server (mis. `UNAUTHORIZED`). */
  readonly code?: string
  /** Detail tambahan dari server. */
  readonly details?: Record<string, unknown>
  /** ID permintaan untuk penelusuran. */
  readonly requestId?: string

  constructor(message: string, options: ApiRequestErrorOptions = {}) {
    super(message)
    this.name = 'ApiRequestError'
    this.status = options.status
    this.code = options.code
    this.details = options.details
    this.requestId = options.requestId
  }
}

/** Bentuk amplop kesalahan yang mungkin diterima dari server. */
interface ErrorEnvelope {
  code?: unknown
  message?: unknown
  details?: unknown
  request_id?: unknown
}

/** Mengambil status HTTP dari objek kesalahan ofetch/$fetch. */
export function extractStatus(error: unknown): number | undefined {
  const candidate = error as { status?: unknown, statusCode?: unknown, response?: { status?: unknown } } | null
  const rawStatus = candidate?.status ?? candidate?.statusCode ?? candidate?.response?.status
  return typeof rawStatus === 'number' ? rawStatus : undefined
}

/** Mengambil data respons (amplop kesalahan) dari objek kesalahan. */
export function extractErrorEnvelope(error: unknown): ErrorEnvelope | undefined {
  const candidate = error as { data?: unknown } | null
  const data = candidate?.data
  if (data && typeof data === 'object') {
    return data as ErrorEnvelope
  }
  return undefined
}

/**
 * Mengubah kesalahan apa pun menjadi `ApiRequestError`.
 * Pesan fallback dipakai bila server tidak mengirimkan `message`.
 */
export function toApiRequestError(error: unknown, fallbackMessage = 'Terjadi kesalahan saat menghubungi server.'): ApiRequestError {
  if (error instanceof ApiRequestError) return error

  const status = extractStatus(error)
  const envelope = extractErrorEnvelope(error)
  const code = typeof envelope?.code === 'string' ? envelope.code : undefined
  const message = typeof envelope?.message === 'string' && envelope.message.length > 0
    ? envelope.message
    : fallbackMessage
  const details = envelope?.details && typeof envelope.details === 'object'
    ? envelope.details as Record<string, unknown>
    : undefined
  const requestId = typeof envelope?.request_id === 'string' ? envelope.request_id : undefined

  return new ApiRequestError(message, { status, code, details, requestId })
}

/** Petakan kode kesalahan menjadi pesan Bahasa Indonesia untuk UI. */
export function errorCodeMessage(code?: string): string | undefined {
  switch (code) {
    case 'UNAUTHORIZED':
      return 'Email/telepon atau kata sandi salah.'
    case 'FORBIDDEN':
      return 'Akun tidak memiliki akses admin.'
    case 'NOT_FOUND':
      return 'Data tidak ditemukan.'
    case 'OUTSIDE_TALAUD_GEOFENCE':
      return 'Koordinat berada di luar wilayah Kabupaten Kepulauan Talaud.'
    case 'RATE_LIMITED':
      return 'Terlalu banyak permintaan. Coba lagi beberapa saat.'
    case 'CONFLICT':
      return 'Permintaan bentrok dengan data terbaru.'
    default:
      return undefined
  }
}
