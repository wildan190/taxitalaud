package com.jetamp.taxitalaud.push

import com.google.firebase.messaging.FirebaseMessaging
import com.jetamp.taxitalaud.data.local.TokenStore
import com.jetamp.taxitalaud.data.repo.TalaudRepository
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlin.coroutines.resume

// Mengelola pendaftaran token FCM perangkat ke backend.
// Token didaftarkan setiap sesi baru dibuat (login/ganti peran), didaftarkan
// ulang saat token berubah (onNewToken), dan dihapus saat logout agar backend
// hanya mengirim push ke perangkat yang masih aktif.
class DeviceRegistrar(
    private val repo: TalaudRepository,
    private val store: TokenStore,
) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    // Daftarkan token FCM perangkat saat ini ke server. Aman dipanggil walau
    // sesi belum ada (diabaikan) maupun berulang (server melakukan upsert).
    fun register() {
        scope.launch {
            val token = currentToken() ?: return@launch
            if (store.accessToken() == null) return@launch
            runCatching { repo.registerDevice(token) }
        }
    }

    // Hapus token perangkat dari server. Dipanggil sebelum sesi dibersihkan
    // agar token akses masih tersedia untuk otorisasi permintaan.
    suspend fun unregister() {
        val token = currentToken() ?: return
        runCatching { repo.unregisterDevice(token) }
    }

    // Mengambil token FCM perangkat saat ini secara suspending.
    private suspend fun currentToken(): String? = suspendCancellableCoroutine { cont ->
        FirebaseMessaging.getInstance().token.addOnCompleteListener { task ->
            if (task.isSuccessful) cont.resume(task.result) else cont.resume(null)
        }
    }
}
