package com.jetamp.taxitalaud.data.repo

import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.remote.ApiException
import com.jetamp.taxitalaud.data.remote.TalaudApi
import io.mockk.coEvery
import io.mockk.mockk
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import retrofit2.HttpException
import retrofit2.Response
import java.io.IOException

// Pemetaan galat transport/HTTP menjadi ApiException berbahasa Indonesia.
class TalaudRepositoryTest {

    private val json = Json { ignoreUnknownKeys = true }

    private fun errorBody(code: String, message: String) =
        """{"code":"$code","message":"$message"}"""
            .toResponseBody("application/json".toMediaType())

    @Test
    fun `geofence ditolak dipetakan ke kode OUTSIDE_TALAUD_GEOFENCE`() = runTest {
        val api = mockk<TalaudApi>()
        coEvery { api.estimate(any()) } throws HttpException(
            Response.error<Any>(
                422,
                errorBody("OUTSIDE_TALAUD_GEOFENCE", "Titik jemput berada di luar wilayah Talaud."),
            ),
        )
        val repo = TalaudRepository(api, json)

        val error = runCatching {
            repo.estimate(GeoPoint(1.47, 124.84), GeoPoint(1.48, 124.85), "TAXI")
        }.exceptionOrNull()

        assertTrue(error is ApiException)
        val apiError = error as ApiException
        assertEquals(ApiException.OUTSIDE_GEOFENCE, apiError.code)
        assertTrue(apiError.isGeofence)
        assertFalse(apiError.isNetwork)
        assertEquals("Titik jemput berada di luar wilayah Talaud.", apiError.message)
        assertEquals(422, apiError.status)
    }

    @Test
    fun `kegagalan jaringan dipetakan ke NETWORK_ERROR`() = runTest {
        val api = mockk<TalaudApi>()
        coEvery { api.geofence() } throws IOException("koneksi terputus")
        val repo = TalaudRepository(api, json)

        val error = runCatching { repo.geofence() }.exceptionOrNull()

        assertTrue(error is ApiException)
        val apiError = error as ApiException
        assertEquals(ApiException.NETWORK, apiError.code)
        assertTrue(apiError.isNetwork)
    }

    @Test
    fun `kode galat tak dikenal memakai prefiks HTTP`() = runTest {
        val api = mockk<TalaudApi>()
        coEvery { api.geofence() } throws HttpException(
            Response.error<Any>(500, errorBody("INTERNAL", "Terjadi kesalahan internal.")),
        )
        val repo = TalaudRepository(api, json)

        val apiError = runCatching { repo.geofence() }.exceptionOrNull() as ApiException
        assertEquals("INTERNAL", apiError.code)
        assertEquals(500, apiError.status)
    }

    @Test
    fun `login mengirim kredensial dan mengembalikan sesi`() = runTest {
        val api = mockk<TalaudApi>()
        coEvery { api.login(any()) } returns com.jetamp.taxitalaud.data.model.AuthSession(
            user = com.jetamp.taxitalaud.data.model.AuthUser(
                id = "u1",
                fullName = "Penumpang Contoh",
                roles = listOf("PASSENGER"),
                activeRole = "PASSENGER",
            ),
            tokens = com.jetamp.taxitalaud.data.model.TokenPair(
                accessToken = "access",
                refreshToken = "refresh",
            ),
        )
        val repo = TalaudRepository(api, json)

        val session = repo.login(" passenger@taxitalaud.test ", "Passenger#2026")

        assertEquals("access", session.tokens.accessToken)
        assertEquals("PASSENGER", session.user.activeRole)
    }
}
