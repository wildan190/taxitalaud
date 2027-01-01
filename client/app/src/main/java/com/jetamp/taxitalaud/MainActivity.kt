package com.jetamp.taxitalaud

import android.graphics.Color
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.testTagsAsResourceId
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.jetamp.taxitalaud.di.AppGraph
import com.jetamp.taxitalaud.ui.auth.AuthViewModel
import com.jetamp.taxitalaud.ui.auth.LoginScreen
import com.jetamp.taxitalaud.ui.driver.DriverScreen
import com.jetamp.taxitalaud.ui.passenger.PassengerScreen
import com.jetamp.taxitalaud.ui.theme.TaxiTalaudTheme

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // Bilah sistem transparan: ikon status putih di atas header oranye,
        // ikon navigasi gelap di atas latar terang.
        enableEdgeToEdge(
            statusBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
            navigationBarStyle = SystemBarStyle.light(Color.TRANSPARENT, Color.TRANSPARENT),
        )
        setContent {
            // Selalu pakai tema terang brand agar oranye Shopee tampil cerah
            // dan konsisten, mengikuti nuansa visual Shopee/Gojek.
            TaxiTalaudTheme(darkTheme = false) {
                TalaudApp()
            }
        }
    }
}

// Navigasi berbasis sesi: belum masuk -> Login; peran DRIVER -> layar driver;
// selain itu -> layar penumpang. Pergantian peran menukar sesi di server.
@Composable
private fun TalaudApp(authViewModel: AuthViewModel = viewModel()) {
    val session by AppGraph.container.tokenStore.session.collectAsStateWithLifecycle()
    val current = session

    Surface(
        // testTagsAsResourceId memungkinkan Maestro membaca testTag Compose.
        modifier = Modifier
            .fillMaxSize()
            .semantics { testTagsAsResourceId = true },
        color = MaterialTheme.colorScheme.background,
    ) {
        when {
            current == null -> LoginScreen(viewModel = authViewModel)
            current.activeRole == "DRIVER" -> DriverScreen(
                session = current,
                onSwitchRole = authViewModel::switchRole,
                onLogout = authViewModel::logout,
            )
            else -> PassengerScreen(
                session = current,
                onSwitchRole = authViewModel::switchRole,
                onLogout = authViewModel::logout,
            )
        }
    }
}
