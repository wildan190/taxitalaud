/**
 * Tipe respons kesehatan layanan API Taxi Talaud.
 */

/** Respons `GET /healthz`. */
export interface HealthResponse {
  status?: string
  app?: string
  version?: string
  env?: string
  time?: string
}

/** Respons `GET /readyz`. */
export interface ReadyResponse {
  status?: 'ready' | 'degraded'
  checks?: {
    postgres?: 'ok' | 'error'
    redis?: 'ok' | 'error'
  }
  websocket_connections?: number
  time?: string
}
