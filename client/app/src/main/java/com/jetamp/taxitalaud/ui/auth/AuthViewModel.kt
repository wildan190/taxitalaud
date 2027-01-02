package com.jetamp.taxitalaud.ui.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.local.TokenStore
import com.jetamp.taxitalaud.data.local.toSession
import com.jetamp.taxitalaud.data.model.AuthSession
import com.jetamp.taxitalaud.data.model.RegisterDriverRequest
import com.jetamp.taxitalaud.data.repo.TalaudRepository
import com.jetamp.taxitalaud.di.AppGraph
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
    // Bila terisi, UI menampilkan langkah verifikasi OTP untuk nomor ini.
    val otpPhone: String? = null,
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
)

// Menangani login password, login OTP, pergantian peran, dan logout.
class AuthViewModel(
    private val repo: TalaudRepository = AppGraph.container.repository,
    private val store: TokenStore = AppGraph.container.tokenStore,
    private val realtime: RealtimeClient = AppGraph.container.realtime,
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

    fun requestOtp(phone: String) {
        if (phone.isBlank()) {
            _state.update { it.copy(error = "Nomor telepon wajib diisi.") }
            return
        }
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null, info = null) }
            runCatching { repo.otpRequest(phone) }
                .onSuccess { resp ->
                    val hint = resp.devCode?.let { "Kode OTP (dev): $it" } ?: "Kode OTP telah dikirim."
                    _state.update {
                        it.copy(loading = false, otpPhone = phone.trim(), info = hint, error = null)
                    }
                }
                .onFailure { fail(it) }
        }
    }

    fun verifyOtp(code: String) {
        val phone = _state.value.otpPhone ?: return
        if (code.isBlank()) {
            _state.update { it.copy(error = "Masukkan kode OTP.") }
            return
        }
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            runCatching { repo.otpVerify(phone, code) }
                .onSuccess { applySession(it) }
                .onFailure { fail(it) }
        }
    }

    fun cancelOtp() {
        _state.update { it.copy(otpPhone = null, info = null, error = null) }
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
        realtime.connect(saved.accessToken)
        _state.update { AuthUiState() }
    }

    private fun fail(error: Throwable) {
        _state.update {
            it.copy(loading = false, error = error.message ?: "Terjadi kesalahan tak terduga.")
        }
    }
}
