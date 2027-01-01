package com.jetamp.taxitalaud.ui.components

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import com.jetamp.taxitalaud.data.local.Session
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

// Tes UI Compose: render komponen utama, validasi tampilan galat, dan ganti peran.
class ComponentsTest {

    @get:Rule
    val composeRule = createComposeRule()

    @Test
    fun spandukPesanMenampilkanGalatDanDapatDitutup() {
        var dismissed = false
        composeRule.setContent {
            MessageBanner(
                message = "Titik berada di luar wilayah Talaud.",
                isError = true,
                onDismiss = { dismissed = true },
            )
        }

        composeRule.onNodeWithText("Titik berada di luar wilayah Talaud.").assertIsDisplayed()
        composeRule.onNodeWithContentDescription("Tutup").performClick()

        assertTrue(dismissed)
    }

    @Test
    fun menuAkunMenampilkanTombolGantiPeranDriver() {
        var switchedRole: String? = null
        val session = Session(
            userId = "u1",
            fullName = "Penumpang Contoh",
            roles = listOf("PASSENGER", "DRIVER"),
            activeRole = "PASSENGER",
            accessToken = "access",
            refreshToken = "refresh",
        )

        composeRule.setContent {
            AccountMenu(
                session = session,
                onSwitchRole = { switchedRole = it },
                onLogout = {},
            )
        }

        composeRule.onNodeWithContentDescription("Akun").performClick()
        composeRule.onNodeWithText("Mode Driver").performClick()

        assertEquals("DRIVER", switchedRole)
    }

    @Test
    fun menuAkunTidakMenampilkanPeranYangTidakDimiliki() {
        val session = Session(
            userId = "u2",
            fullName = "Penumpang Tanpa Driver",
            roles = listOf("PASSENGER"),
            activeRole = "PASSENGER",
            accessToken = "access",
            refreshToken = "refresh",
        )

        composeRule.setContent {
            AccountMenu(session = session, onSwitchRole = {}, onLogout = {})
        }

        composeRule.onNodeWithContentDescription("Akun").performClick()
        composeRule.onNodeWithText("Mode Driver").assertDoesNotExist()
    }
}
