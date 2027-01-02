package com.jetamp.taxitalaud

import android.Manifest
import android.content.pm.PackageManager
import android.graphics.Color
import android.os.Build
import android.os.Bundle
import android.widget.Toast
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.testTagsAsResourceId
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.jetamp.taxitalaud.di.AppGraph
import com.jetamp.taxitalaud.ui.auth.AuthViewModel
import com.jetamp.taxitalaud.ui.auth.LoginScreen
import com.jetamp.taxitalaud.ui.driver.DriverScreen
import com.jetamp.taxitalaud.ui.passenger.PassengerScreen
import com.jetamp.taxitalaud.ui.theme.TaxiTalaudTheme
import com.jetamp.taxitalaud.ui.update.UpdateDialog
import com.jetamp.taxitalaud.ui.update.UpdateViewModel
import com.jetamp.taxitalaud.util.openUrlInBrowser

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
private fun TalaudApp(
    authViewModel: AuthViewModel = viewModel(),
    updateViewModel: UpdateViewModel = viewModel(),
) {
    val session by AppGraph.container.tokenStore.session.collectAsStateWithLifecycle()
    val authState by authViewModel.state.collectAsStateWithLifecycle()
    val updateState by updateViewModel.state.collectAsStateWithLifecycle()
    val current = session
    val snackbarHostState = remember { SnackbarHostState() }
    val context = LocalContext.current

    // Izin lokasi diminta begitu pengguna masuk supaya titik jemput, posisi
    // driver, dan heartbeat memakai GPS perangkat — bukan pusat peta. Status
    // izin disimpan agar layar penumpang bisa mengisi titik jemput default dari
    // GPS perangkat begitu izin diberikan.
    var locationGranted by remember { mutableStateOf(AppGraph.container.location.hasPermission()) }
    val locationPermission = rememberLauncherForActivityResult(
        ActivityResultContracts.RequestMultiplePermissions(),
    ) { granted ->
        val allowed = granted[Manifest.permission.ACCESS_FINE_LOCATION] == true ||
            granted[Manifest.permission.ACCESS_COARSE_LOCATION] == true
        locationGranted = allowed || AppGraph.container.location.hasPermission()
        if (!allowed) {
            Toast.makeText(
                context,
                "Izin lokasi ditolak. Titik jemput memakai pusat kota.",
                Toast.LENGTH_LONG,
            ).show()
        }
    }

    LaunchedEffect(current != null) {
        if (current != null && !AppGraph.container.location.hasPermission()) {
            locationPermission.launch(
                arrayOf(
                    Manifest.permission.ACCESS_FINE_LOCATION,
                    Manifest.permission.ACCESS_COARSE_LOCATION,
                ),
            )
        }
    }

    // Izin notifikasi (Android 13+) diminta setelah pengguna masuk supaya
    // pembaruan perjalanan (driver dapat, driver mendekat, dsb.) dapat tampil.
    val notificationPermission = rememberLauncherForActivityResult(
        ActivityResultContracts.RequestPermission(),
    ) { }

    LaunchedEffect(current != null) {
        if (current != null && Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            val granted = ContextCompat.checkSelfPermission(
                context,
                Manifest.permission.POST_NOTIFICATIONS,
            ) == PackageManager.PERMISSION_GRANTED
            if (!granted) notificationPermission.launch(Manifest.permission.POST_NOTIFICATIONS)
        }
    }

    // Saat layar dalam aplikasi aktif, kegagalan aksi akun (mis. ganti peran)
    // ditampilkan sebagai snackbar karena layar login tidak sedang tampil.
    LaunchedEffect(authState.error, current) {
        val message = authState.error
        if (current != null && message != null) {
            snackbarHostState.showSnackbar(message)
            authViewModel.dismissMessages()
        }
    }

    // Pesan dari alur pembaruan aplikasi (mis. unduhan gagal) ditampilkan
    // sebagai snackbar di atas layar apa pun.
    LaunchedEffect(updateState.message) {
        val message = updateState.message
        if (message != null) {
            snackbarHostState.showSnackbar(message)
            updateViewModel.clearMessage()
        }
    }

    Surface(
        // testTagsAsResourceId memungkinkan Maestro membaca testTag Compose.
        modifier = Modifier
            .fillMaxSize()
            .semantics { testTagsAsResourceId = true },
        color = MaterialTheme.colorScheme.background,
    ) {
        Box(Modifier.fillMaxSize()) {
            when {
                current == null -> LoginScreen(viewModel = authViewModel)
                current.activeRole == "DRIVER" -> DriverScreen(
                    session = current,
                    onSwitchRole = authViewModel::switchRole,
                    onLogout = authViewModel::logout,
                )
                else -> PassengerScreen(
                    session = current,
                    locationGranted = locationGranted,
                    onSwitchRole = authViewModel::switchRole,
                    onLogout = authViewModel::logout,
                )
            }
            SnackbarHost(
                hostState = snackbarHostState,
                modifier = Modifier.align(Alignment.BottomCenter),
            )
            // Dialog pembaruan tampil di atas layar apa pun begitu rilis baru
            // terdeteksi (aplikasi tidak dipasarkan di Play Store).
            val update = updateState.update
            if (updateState.visible && update != null) {
                UpdateDialog(
                    update = update,
                    downloading = updateState.downloading,
                    downloaded = updateState.downloaded,
                    progress = updateState.progress,
                    onDownload = updateViewModel::download,
                    onInstall = updateViewModel::install,
                    onOpenRelease = { openUrlInBrowser(context, update.releaseUrl) },
                    onDismiss = updateViewModel::dismiss,
                )
            }
        }
    }
}
