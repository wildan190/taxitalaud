/**
 * Barrel tipe bersama yang mereplikasi kontrak API Taxi Talaud
 * (lihat `api-go/docs/openapi.yaml`, bagian `components.schemas`).
 *
 * Tipe dipecah per domain pada file di sekitar folder ini dan
 * di-re-export ulang di sini agar import lama seperti
 * `import type { X } from '~/types/api'` tetap berfungsi.
 */

export * from './enums'
export * from './common'
export * from './health'
export * from './auth'
export * from './driver'
export * from './trip'
export * from './admin'
