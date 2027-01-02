package com.jetamp.taxitalaud.realtime

import com.jetamp.taxitalaud.data.model.WsMessage
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import java.util.concurrent.TimeUnit
import kotlin.math.min

// Klien WebSocket `/api/v1/ws` untuk pembaruan trip realtime.
// Token dikirim via query `access_token` (sebagian perangkat tidak dapat
// menyetel header saat handshake WebSocket).
//
// Klien menangani sambung ulang otomatis: bila koneksi gagal/putus, klien
// mencoba menyambung kembali dengan exponential backoff (1s, 2s, 4s, ... di
// batasi 30s; direset begitu berhasil) tanpa perlu dipanggil ulang dari luar.
// Seluruh langganan trip aktif dikirim ulang setelah tersambung kembali.
class RealtimeClient(
    private val baseUrl: String,
    private val json: Json,
) {
    private val client = OkHttpClient.Builder()
        .pingInterval(20, TimeUnit.SECONDS)
        .build()

    // Scope jangka panjang milik klien; hanya dipakai menjadwalkan percobaan
    // sambung ulang sehingga tidak ada koroutine yang berjalan saat idle.
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    // Melindungi perubahan state internal yang datang dari thread OkHttp.
    private val lock = Any()

    private var socket: WebSocket? = null
    // Sumber token terbaru; dibaca ulang setiap kali menyambung/menyambung ulang
    // agar koneksi memakai access token yang belum kedaluwarsa.
    private var tokenProvider: (() -> String?)? = null
    private var currentToken: String? = null
    private var reconnectJob: Job? = null
    private var attempt = 0

    // Menandai klien dihentikan lewat close(); selama true tidak ada percobaan
    // sambung ulang yang dijadwalkan.
    @Volatile
    private var closed = false

    // Daftar trip yang sedang di-subscribe; dikirim ulang setiap kali tersambung.
    private val subscriptions = linkedSetOf<String>()

    private val _events = MutableSharedFlow<WsMessage>(extraBufferCapacity = 64)
    val events: SharedFlow<WsMessage> = _events.asSharedFlow()

    private val _connected = MutableStateFlow(false)
    val connected: StateFlow<Boolean> = _connected.asStateFlow()

    fun connect(tokenProvider: () -> String?) {
        synchronized(lock) {
            closed = false
            this.tokenProvider = tokenProvider
            val token = tokenProvider() ?: return
            currentToken = token
            if (socket != null || reconnectJob?.isActive == true) return
            attempt = 0
            openSocketLocked(token)
        }
    }

    // Menyambung ulang memakai token terbaru (mis. setelah access token
    // diperbarui). Hanya bertindak bila klien memang sedang ingin tersambung.
    fun reconnectWithFreshToken() {
        synchronized(lock) {
            if (closed) return
            val token = tokenProvider?.invoke() ?: return
            if (token == currentToken && socket != null) return
            currentToken = token
            reconnectJob?.cancel()
            reconnectJob = null
            socket?.close(1000, "token diperbarui")
            socket = null
            attempt = 0
            openSocketLocked(token)
        }
    }

    fun subscribeTrip(tripId: String) {
        if (tripId.isBlank()) return
        synchronized(lock) { subscriptions.add(tripId) }
        sendSubscribe(tripId)
    }

    // Menghentikan koneksi dan semua percobaan sambung ulang secara permanen
    // sampai connect() dipanggil lagi.
    fun close() {
        synchronized(lock) {
            closed = true
            reconnectJob?.cancel()
            reconnectJob = null
            socket?.close(1000, "keluar")
            socket = null
            tokenProvider = null
            currentToken = null
            attempt = 0
            subscriptions.clear()
        }
        _connected.value = false
    }

    private fun openSocketLocked(token: String) {
        val request = Request.Builder().url(wsUrl(baseUrl, token)).build()
        socket = client.newWebSocket(request, listener())
    }

    private fun listener(): WebSocketListener = object : WebSocketListener() {
        override fun onOpen(webSocket: WebSocket, response: Response) {
            synchronized(lock) {
                if (closed || socket !== webSocket) {
                    webSocket.close(1000, "keluar")
                    return
                }
                // Tersambung berhasil: reset backoff dan batalkan jadwal ulang.
                attempt = 0
                reconnectJob?.cancel()
                reconnectJob = null
            }
            _connected.value = true
            resubscribe()
        }

        override fun onMessage(webSocket: WebSocket, text: String) {
            runCatching { json.decodeFromString(WsMessage.serializer(), text) }
                .getOrNull()
                ?.let { _events.tryEmit(it) }
        }

        override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
            handleDisconnect(webSocket)
        }

        override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
            handleDisconnect(webSocket)
        }
    }

    // Menandai koneksi terputus dan menjadwalkan sambung ulang dengan backoff.
    private fun handleDisconnect(webSocket: WebSocket) {
        _connected.value = false
        synchronized(lock) {
            if (socket === webSocket) socket = null
            // Socket lain masih aktif (mis. hasil sambung ulang) — jangan ganggu.
            if (socket != null) return
            if (closed || tokenProvider == null) return
            if (reconnectJob?.isActive == true) return

            val delayMs = backoffDelay(attempt)
            attempt += 1
            reconnectJob = scope.launch {
                delay(delayMs)
                synchronized(lock) {
                    if (!closed) {
                        val token = tokenProvider?.invoke()
                        if (token != null && socket == null) {
                            currentToken = token
                            openSocketLocked(token)
                        }
                    }
                }
            }
        }
    }

    private fun sendSubscribe(tripId: String) {
        val current = synchronized(lock) { socket }
        current?.send(subscribePayload(tripId))
    }

    private fun resubscribe() {
        val trips = synchronized(lock) { subscriptions.toList() }
        trips.forEach { tripId -> sendSubscribe(tripId) }
    }

    companion object {
        private const val BASE_BACKOFF_MS = 1_000L
        private const val MAX_BACKOFF_MS = 30_000L

        // Exponential backoff: 1s, 2s, 4s, ... dibatasi MAX_BACKOFF_MS.
        internal fun backoffDelay(attempt: Int): Long {
            val factor = 1L shl min(attempt.coerceAtLeast(0), 5)
            return min(BASE_BACKOFF_MS * factor, MAX_BACKOFF_MS)
        }

        internal fun subscribePayload(tripId: String): String =
            """{"action":"subscribe","trip_id":"$tripId"}"""

        // Mengubah basis URL HTTP(S) menjadi URL WebSocket.
        fun wsUrl(baseUrl: String, token: String): String {
            val ws = baseUrl
                .replaceFirst("https://", "wss://")
                .replaceFirst("http://", "ws://")
                .trimEnd('/')
            return "$ws/api/v1/ws?access_token=$token"
        }
    }
}
