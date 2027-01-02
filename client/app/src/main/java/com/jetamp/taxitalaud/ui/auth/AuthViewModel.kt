package com.jetamp.taxitalaud.ui.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.local.TokenStore
import com.jetamp.taxitalaud.data.local.toSession
import com.jetamp.taxitalaud.data.model.AuthSession
import com.jetamp.taxitalaud.data.model.RegisterDriverRequest
import com.jetamp.taxitalaud.data.repo.TalaudRepository
import com.jetamp.taxitalaud.di.AppGraph
import com.jetamp.taxitalaud.push.DeviceRegistrar
import com.jetamp.taxitalaud.realtime.RealtimeClient
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

// Status layar autentikasi.
data class AuthUiState(
    val loading: Boolean = false,
    val error: String? = null,
    val info: String? = null,
)

// Isian formulir pendaftaran akun (penumpang atau driver).
data class RegisterInput(
    val fullName: String,
    val email: String,
    val phone: String,
    val password: String,
    val confirmPassword: String,
    val asDriver: Boolean = false,
    val licenseNumber: String = "",
    val vehicleType: String = "TAXI",
    val vehiclePlate: String = "",
    val vehicleBrand: String = "",
    val vehicleColor: String = "",
    // Driver bersedia menerima order GoKirim (antar paket).
    val canServeDelivery: Boolean = false,
)

// Menangani login password, pendaftaran akun, pergantian peran, dan logout.
class AuthViewModel(
    private val repo: TalaudRepository = AppGraph.container.repository,
    private val store: TokenStore = AppGraph.container.tokenStore,
    private val realtime: RealtimeClient = AppGraph.container.realtime,
    private val devices: DeviceRegistrar = AppGraph.container.deviceRegistrar,
) : ViewModel() {

    private val _state = MutableStateFlow(AuthUiState())
    val state: StateFlow<AuthUiState> = _state.asStateFlow()

    val session = store.session

    fun login(login: String, password: String) {
        if (login.isBlank() || password.isBlank()) {
            _state.update { it.copy(error = "Email/telepon dan kata sandi wajib diisi.") }
            return
        }
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null, info = null) }
            runCatching { repo.login(login, password) }
                .onSuccess { applySession(it) }
                .onFailure { fail(it) }
        }
    }

    // Login atau daftar penumpang lewat Google memakai ID token dari perangkat.
    fun loginWithGoogle(idToken: String) {
        if (idToken.isBlank()) {
            _state.update { it.copy(error = "ID token Google tidak tersedia.") }
            return
        }
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null, info = null) }
            runCatching { repo.loginWithGoogle(idToken) }
                .onSuccess { applySession(it) }
                .onFailure { fail(it) }
        }
    }

    // Menampilkan pesan galat dari alur di luar ViewModel (mis. Google Sign-In).
    fun reportError(message: String) {
        _state.update { it.copy(loading = false, error = message) }
    }

    // Mendaftarkan akun baru (penumpang atau driver); server langsung menerbitkan sesi.
    fun register(input: RegisterInput) {
        if (input.fullName.isBlank() || input.email.isBlank() || input.phone.isBlank()) {
            _state.update { it.copy(error = "Nama, email, dan nomor telepon wajib diisi.") }
            return
        }
        if (input.password.length < 8) {
            _state.update { it.copy(error = "Kata sandi minimal 8 karakter.") }
            return
        }
        if (input.password != input.confirmPassword) {
            _state.update { it.copy(error = "Konfirmasi kata sandi tidak cocok.") }
            return
        }
        if (input.asDriver && (input.licenseNumber.isBlank() || input.vehiclePlate.isBlank())) {
            _state.update {
                it.copy(error = "Nomor SIM dan plat kendaraan wajib diisi untuk pendaftaran driver.")
            }
            return
        }
        val driver = if (input.asDriver) {
            RegisterDriverRequest(
                licenseNumber = input.licenseNumber.trim(),
                vehicleType = input.vehicleType,
                vehiclePlate = input.vehiclePlate.trim(),
                vehicleBrand = input.vehicleBrand.trim(),
                vehicleColor = input.vehicleColor.trim(),
                canServeDelivery = input.canServeDelivery,
            )
        } else {
            null
        }
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null, info = null) }
            runCatching {
                repo.register(
                    fullName = input.fullName,
                    email = input.email,
                    phone = input.phone,
                    password = input.password,
                    role = if (input.asDriver) "DRIVER" else "PASSENGER",
                    driver = driver,
                )
            }
                .onSuccess { applySession(it) }
                .onFailure { fail(it) }
        }
    }

    // Berpindah peran aktif (PASSENGER <-> DRIVER). Token baru diterbitkan server.
    fun switchRole(role: String) {
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            runCatching { repo.switchRole(role) }
                .onSuccess { applySession(it) }
                .onFailure { fail(it) }
        }
    }

    fun logout() {
        val refresh = store.current()?.refreshToken
        viewModelScope.launch {
            if (!refresh.isNullOrBlank()) {
                runCatching { repo.logout(refresh) }
            }
            // Hapus token push perangkat sebelum sesi dibersihkan agar backend
            // berhenti mengirim notifikasi ke perangkat ini.
            devices.unregister()
            realtime.close()
            store.clear()
            _state.update { AuthUiState() }
        }
    }

    fun dismissMessages() {
        _state.update { it.copy(error = null, info = null) }
    }

    private fun applySession(session: AuthSession) {
        val saved = session.toSession()
        store.save(saved)
        // Token dibaca lewat penyedia agar sambung ulang WebSocket selalu memakai
        // access token terbaru (hasil pembaruan otomatis).
        realtime.connect { store.accessToken() }
        // Daftarkan token FCM perangkat untuk sesi akun ini (server upsert).
        devices.register()
        _state.update { AuthUiState() }
    }

    private fun fail(error: Throwable) {
        _state.update {
            it.copy(loading = false, error = error.message ?: "Terjadi kesalahan tak terduga.")
        }
    }
}
