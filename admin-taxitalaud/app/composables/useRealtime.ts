/**
 * Klien WebSocket realtime (`GET /api/v1/ws`).
 * Hanya aktif di sisi klien. Akun ADMIN otomatis menerima siaran admin.
 */
import type { RealtimeMessage } from '~/types/api'

/**
 * Menghubungkan komponen ke kanal realtime selama siklus hidupnya.
 * @param onEvent dipanggil setiap pesan JSON diterima.
 */
export function useRealtime(onEvent: (message: RealtimeMessage) => void) {
  const config = useRuntimeConfig()
  const auth = useAuth()

  const connected = ref(false)
  let socket: WebSocket | null = null
  let closedByUser = false

  /** Menyusun URL WebSocket dari `apiBase` beserta token akses. */
  function buildUrl(): string {
    const base = String(config.public.apiBase).replace(/^http/, 'ws').replace(/\/$/, '')
    const token = auth.accessToken.value
    return token ? `${base}/api/v1/ws?access_token=${encodeURIComponent(token)}` : `${base}/api/v1/ws`
  }

  /** Membuka koneksi WebSocket. */
  function connect() {
    if (import.meta.server || socket) return
    closedByUser = false
    try {
      socket = new WebSocket(buildUrl())
    } catch {
      socket = null
      return
    }

    socket.addEventListener('open', () => {
      connected.value = true
    })
    socket.addEventListener('message', (event) => {
      try {
        const parsed = JSON.parse(String(event.data)) as RealtimeMessage
        onEvent(parsed)
      } catch {
        // Abaikan pesan non-JSON.
      }
    })
    socket.addEventListener('close', () => {
      connected.value = false
      socket = null
      if (!closedByUser) {
        // Sambung ulang setelah jeda singkat.
        setTimeout(() => connect(), 3000)
      }
    })
    socket.addEventListener('error', () => {
      socket?.close()
    })
  }

  /** Menutup koneksi WebSocket tanpa sambung ulang. */
  function disconnect() {
    closedByUser = true
    connected.value = false
    socket?.close()
    socket = null
  }

  onMounted(connect)
  onBeforeUnmount(disconnect)

  return { connected, connect, disconnect }
}
