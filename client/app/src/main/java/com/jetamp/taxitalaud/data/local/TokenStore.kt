package com.jetamp.taxitalaud.data.local

import android.content.Context
import android.content.SharedPreferences
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKeys
import com.jetamp.taxitalaud.data.model.AuthSession
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

// Sesi login yang aktif di perangkat. Disimpan pada penyimpanan terenkripsi
// agar sesi tetap ada setelah aplikasi ditutup (penting saat sinyal putus)
// namun token tidak mudah dibaca dari luar aplikasi.
data class Session(
    val userId: String,
    val fullName: String,
    val roles: List<String>,
    val activeRole: String,
    val accessToken: String,
    val refreshToken: String,
    val driverStatus: String? = null,
) {
    val isPassenger: Boolean get() = roles.contains("PASSENGER")
    val isDriver: Boolean get() = roles.contains("DRIVER")
    val isAdmin: Boolean get() = roles.contains("ADMIN")
}

// Mengubah sesi autentikasi dari server menjadi sesi perangkat.
fun AuthSession.toSession(): Session = Session(
    userId = user.id,
    fullName = user.fullName,
    roles = user.roles,
    activeRole = user.activeRole,
    accessToken = tokens.accessToken,
    refreshToken = tokens.refreshToken,
    driverStatus = driverStatus,
)

// Penyimpanan sesi + pembaca token untuk interceptor.
// Token disimpan memakai EncryptedSharedPreferences (AES256). Bila penyimpanan
// terenkripsi gagal dibuat/dibaca (mis. keyset rusak), sesi dianggap kosong dan
// aplikasi diminta login ulang tanpa crash.
class TokenStore(context: Context) {

    private val appContext = context.applicationContext

    // Penyimpanan lama (versi sebelumnya) yang belum terenkripsi. Dihapus setelah
    // migrasi satu kali ke penyimpanan terenkripsi.
    private val legacyPrefs: SharedPreferences =
        appContext.getSharedPreferences(PREFS, Context.MODE_PRIVATE)

    private val prefs: SharedPreferences? = createEncrypted(appContext)

    // Pastikan migrasi hanya berjalan sekali per instance.
    private var migrated = false

    private val _session = MutableStateFlow(load())
    val session: StateFlow<Session?> = _session.asStateFlow()

    fun current(): Session? = _session.value

    fun accessToken(): String? = _session.value?.accessToken

    fun save(session: Session) {
        persist(session)
        _session.value = session
    }

    fun updateActiveRole(role: String) {
        val existing = _session.value ?: return
        save(existing.copy(activeRole = role))
    }

    fun updateDriverStatus(status: String?) {
        val existing = _session.value ?: return
        save(existing.copy(driverStatus = status))
    }

    fun clear() {
        runCatching { prefs?.edit()?.clear()?.apply() }
        runCatching { legacyPrefs.edit().clear().apply() }
        _session.value = null
    }

    // Membuat penyimpanan terenkripsi. Bila gagal (mis. keyset rusak), kembalikan
    // null agar aplikasi tetap berjalan dan meminta login ulang.
    private fun createEncrypted(context: Context): SharedPreferences? = runCatching {
        val masterKeyAlias = MasterKeys.getOrCreate(MasterKeys.AES256_GCM_SPEC)
        EncryptedSharedPreferences.create(
            ENCRYPTED_PREFS,
            masterKeyAlias,
            context,
            EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
            EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM,
        )
    }.getOrNull()

    // Memindahkan sesi lama dari SharedPreferences biasa ke penyimpanan
    // terenkripsi, lalu menghapus salinan lama agar token tidak lagi tersimpan
    // dalam bentuk terbuka.
    private fun migrateIfNeeded() {
        if (migrated) return
        migrated = true
        val target = prefs ?: return
        val legacyAccess = legacyPrefs.getString(KEY_ACCESS, null)
        if (legacyAccess == null) return
        if (target.getString(KEY_ACCESS, null) == null) {
            target.edit()
                .putString(KEY_USER_ID, legacyPrefs.getString(KEY_USER_ID, null))
                .putString(KEY_FULL_NAME, legacyPrefs.getString(KEY_FULL_NAME, null))
                .putString(KEY_ROLES, legacyPrefs.getString(KEY_ROLES, null))
                .putString(KEY_ACTIVE_ROLE, legacyPrefs.getString(KEY_ACTIVE_ROLE, null))
                .putString(KEY_ACCESS, legacyAccess)
                .putString(KEY_REFRESH, legacyPrefs.getString(KEY_REFRESH, null))
                .putString(KEY_DRIVER_STATUS, legacyPrefs.getString(KEY_DRIVER_STATUS, null))
                .apply()
        }
        legacyPrefs.edit().clear().apply()
    }

    private fun persist(session: Session) {
        val target = prefs ?: return
        target.edit()
            .putString(KEY_USER_ID, session.userId)
            .putString(KEY_FULL_NAME, session.fullName)
            .putString(KEY_ROLES, session.roles.joinToString(","))
            .putString(KEY_ACTIVE_ROLE, session.activeRole)
            .putString(KEY_ACCESS, session.accessToken)
            .putString(KEY_REFRESH, session.refreshToken)
            .putString(KEY_DRIVER_STATUS, session.driverStatus)
            .apply()
    }

    private fun load(): Session? {
        migrateIfNeeded()
        // Kegagalan dekripsi (mis. key rusak) tidak boleh membuat aplikasi crash:
        // bersihkan sesi lalu kembalikan null agar pengguna diarahkan ke login.
        return runCatching { readSession() }.getOrElse {
            runCatching { prefs?.edit()?.clear()?.apply() }
            runCatching { legacyPrefs.edit().clear().apply() }
            null
        }
    }

    private fun readSession(): Session? {
        val store = prefs ?: return null
        val access = store.getString(KEY_ACCESS, null) ?: return null
        val userId = store.getString(KEY_USER_ID, null) ?: return null
        return Session(
            userId = userId,
            fullName = store.getString(KEY_FULL_NAME, "").orEmpty(),
            roles = store.getString(KEY_ROLES, "").orEmpty()
                .split(",").filter { it.isNotBlank() },
            activeRole = store.getString(KEY_ACTIVE_ROLE, "PASSENGER").orEmpty()
                .ifBlank { "PASSENGER" },
            accessToken = access,
            refreshToken = store.getString(KEY_REFRESH, "").orEmpty(),
            driverStatus = store.getString(KEY_DRIVER_STATUS, null),
        )
    }

    private companion object {
        const val PREFS = "talaud_session"
        const val ENCRYPTED_PREFS = "talaud_session_enc"
        const val KEY_USER_ID = "userId"
        const val KEY_FULL_NAME = "fullName"
        const val KEY_ROLES = "roles"
        const val KEY_ACTIVE_ROLE = "activeRole"
        const val KEY_ACCESS = "accessToken"
        const val KEY_REFRESH = "refreshToken"
        const val KEY_DRIVER_STATUS = "driverStatus"
    }
}
