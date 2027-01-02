package com.jetamp.taxitalaud.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement

// DTO autentikasi & akun pengguna.
// Mengikuti kontrak OpenAPI di `api-go/docs/openapi.yaml`; setiap kolom opsional
// diberi nilai bawaan agar JSON yang belum lengkap tetap dapat dideserialisasi.

@Serializable
data class AuthUser(
    val id: String = "",
    @SerialName("full_name") val fullName: String = "",
    val roles: List<String> = emptyList(),
    @SerialName("active_role") val activeRole: String = "PASSENGER",
)

@Serializable
data class TokenPair(
    @SerialName("access_token") val accessToken: String = "",
    @SerialName("refresh_token") val refreshToken: String = "",
    @SerialName("token_type") val tokenType: String = "Bearer",
    @SerialName("expires_in") val expiresIn: Long = 0,
    @SerialName("expires_at") val expiresAt: String? = null,
    @SerialName("refresh_expires_at") val refreshExpiresAt: String? = null,
)

@Serializable
data class AuthSession(
    val user: AuthUser,
    val tokens: TokenPair,
    @SerialName("driver_status") val driverStatus: String? = null,
)

@Serializable
data class LoginRequest(val login: String, val password: String, val role: String? = null)

// Login/daftar penumpang lewat Google: ID token Firebase (hasil sign-in Google)
// dikirim ke server untuk diverifikasi, lalu server menerbitkan sesi.
@Serializable
data class GoogleLoginRequest(@SerialName("id_token") val idToken: String)

@Serializable
data class RegisterDriverRequest(
    @SerialName("license_number") val licenseNumber: String,
    @SerialName("vehicle_type") val vehicleType: String,
    @SerialName("vehicle_plate") val vehiclePlate: String,
    @SerialName("vehicle_brand") val vehicleBrand: String,
    @SerialName("vehicle_color") val vehicleColor: String,
    // Driver bersedia menerima order GoKirim (antar paket) di samping angkutan orang.
    @SerialName("can_serve_delivery") val canServeDelivery: Boolean = false,
)

@Serializable
data class RegisterRequest(
    @SerialName("full_name") val fullName: String,
    val email: String,
    val phone: String,
    val password: String,
    val role: String = "PASSENGER",
    val driver: RegisterDriverRequest? = null,
)

@Serializable
data class OtpRequestBody(val phone: String)

@Serializable
data class OtpRequestResponse(
    @SerialName("expires_at") val expiresAt: String? = null,
    @SerialName("dev_code") val devCode: String? = null,
)

@Serializable
data class OtpVerifyBody(val phone: String, val code: String)

@Serializable
data class RefreshBody(@SerialName("refresh_token") val refreshToken: String)

@Serializable
data class SwitchRoleBody(val role: String)

// Body pendaftaran token perangkat FCM. Server menolak field tak dikenal,
// sehingga body pendaftaran dan penghapusan dipisah sesuai kontrak masing-masing.
@Serializable
data class RegisterDeviceBody(val token: String, val platform: String = "android")

@Serializable
data class UnregisterDeviceBody(val token: String)

@Serializable
data class ApiError(
    val code: String = "",
    val message: String = "",
    val details: JsonElement? = null,
    @SerialName("request_id") val requestId: String? = null,
)

@Serializable
data class MeResponse(
    val user: AuthUser,
    val email: String = "",
    val phone: String = "",
    val status: String = "ACTIVE",
    val driver: Driver? = null,
)
