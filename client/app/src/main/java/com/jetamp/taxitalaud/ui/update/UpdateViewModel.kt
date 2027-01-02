package com.jetamp.taxitalaud.ui.update

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.model.AppUpdate
import com.jetamp.taxitalaud.data.repo.UpdateChecker
import com.jetamp.taxitalaud.di.AppGraph
import com.jetamp.taxitalaud.platform.UpdateInstaller
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

// Status dialog pembaruan aplikasi.
data class UpdateUiState(
    val update: AppUpdate? = null,
    val downloading: Boolean = false,
    val downloaded: Boolean = false,
    // Kemajuan unduhan 0f..1f; null berarti belum diketahui (indikator tanpa nilai).
    val progress: Float? = null,
    // Pengguna diminta mengizinkan "pasang aplikasi tidak dikenal" lebih dulu.
    val needsPermission: Boolean = false,
    val message: String? = null,
    // Pengguna menutup dialog; tidak muncul lagi sampai pemeriksaan berikutnya.
    val dismissed: Boolean = false,
) {
    // Dialog hanya tampil bila ada versi baru dan belum ditutup pengguna.
    val visible: Boolean get() = update != null && !dismissed
}

// Memeriksa, mengunduh, dan memasang pembaruan APK dari GitHub Releases.
// Aplikasi tidak dipasarkan di Play Store sehingga pembaruan bertumpu pada
// rilis GitHub repo (lihat UpdateChecker & UpdateInstaller).
class UpdateViewModel(app: Application) : AndroidViewModel(app) {

    private val checker: UpdateChecker = AppGraph.container.updateChecker
    private val installer = UpdateInstaller(app)

    private val _state = MutableStateFlow(UpdateUiState())
    val state: StateFlow<UpdateUiState> = _state.asStateFlow()

    init {
        check()
    }

    // Memeriksa rilis terbaru. Kegagalan diperlakukan sebagai "tidak ada
    // pembaruan" supaya pemeriksaan tidak mengganggu penggunaan aplikasi.
    fun check() {
        viewModelScope.launch {
            val update = runCatching { checker.latest() }.getOrNull()
            _state.update { it.copy(update = update) }
        }
    }

    // Mengunduh APK pembaruan memakai DownloadManager lalu memantau kemajuannya.
    fun download() {
        val update = _state.value.update ?: return
        if (update.apkUrl.isBlank()) {
            _state.update { it.copy(message = "Tautan APK tidak tersedia untuk perangkat ini.") }
            return
        }
        _state.update { it.copy(downloading = true, progress = null, message = null) }
        val started = runCatching {
            installer.download(update) {
                _state.update { it.copy(downloading = false, downloaded = true, progress = 1f) }
            }
        }.isSuccess
        if (!started) {
            _state.update { it.copy(downloading = false, message = "Gagal mengunduh pembaruan.") }
            return
        }
        monitorProgress()
    }

    // Menanyakan kemajuan unduhan secara berkala sampai unduhan selesai.
    private fun monitorProgress() {
        viewModelScope.launch {
            while (_state.value.downloading) {
                installer.progress()?.let { value -> _state.update { it.copy(progress = value) } }
                delay(POLL_INTERVAL_MS)
            }
        }
    }

    // Membuka pemasang paket. Bila izin sumber tidak dikenal belum diberikan,
    // pengguna diarahkan ke pengaturan izin terlebih dahulu.
    fun install() {
        if (!installer.canInstallPackages()) {
            _state.update { it.copy(needsPermission = true) }
            installer.openInstallSettings()
            return
        }
        if (!installer.installDownloaded()) {
            _state.update { it.copy(message = "Berkas pembaruan belum siap.") }
        }
    }

    fun dismiss() {
        _state.update { it.copy(dismissed = true) }
    }

    fun clearMessage() {
        _state.update { it.copy(message = null) }
    }

    override fun onCleared() {
        installer.dispose()
    }

    private companion object {
        // Selang penanyaan kemajuan unduhan dari DownloadManager.
        const val POLL_INTERVAL_MS = 400L
    }
}
