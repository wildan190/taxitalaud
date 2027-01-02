package com.jetamp.taxitalaud.ui.auth

import android.content.Context
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.credentials.CredentialManager
import androidx.credentials.CustomCredential
import androidx.credentials.GetCredentialRequest
import androidx.credentials.exceptions.GetCredentialCancellationException
import androidx.credentials.exceptions.GetCredentialException
import androidx.credentials.exceptions.NoCredentialException
import com.google.android.gms.tasks.Tasks
import com.google.android.libraries.identity.googleid.GetGoogleIdOption
import com.google.android.libraries.identity.googleid.GoogleIdTokenCredential
import com.google.firebase.auth.FirebaseAuth
import com.google.firebase.auth.GoogleAuthProvider
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

// Meminta ID token Google dari Credential Manager (dialog pemilih akun Android).
// Melempar IllegalStateException dengan pesan ramah bila dibatalkan atau tidak
// ada akun Google di perangkat.
private suspend fun requestGoogleIdToken(context: Context, serverClientId: String): String {
    val option = GetGoogleIdOption.Builder()
        // false agar akun baru (daftar) juga ditampilkan, bukan hanya yang pernah masuk.
        .setFilterByAuthorizedAccounts(false)
        .setServerClientId(serverClientId)
        .setAutoSelectEnabled(false)
        .build()
    val request = GetCredentialRequest.Builder()
        .addCredentialOption(option)
        .build()

    val result = try {
        CredentialManager.create(context).getCredential(context, request)
    } catch (e: GetCredentialCancellationException) {
        throw IllegalStateException("Login Google dibatalkan.")
    } catch (e: NoCredentialException) {
        throw IllegalStateException("Belum ada akun Google di perangkat ini.")
    } catch (e: GetCredentialException) {
        throw IllegalStateException(e.message ?: "Gagal memulai login Google.")
    }

    val credential = result.credential
    if (credential is CustomCredential &&
        credential.type == GoogleIdTokenCredential.TYPE_GOOGLE_ID_TOKEN_CREDENTIAL
    ) {
        return GoogleIdTokenCredential.createFrom(credential.data).idToken
    }
    throw IllegalStateException("Kredensial Google tidak dikenali.")
}

// Menukar ID token Google dengan kredensial Firebase lalu mengembalikan ID token
// Firebase — token inilah yang dikirim ke backend untuk diverifikasi.
internal suspend fun requestFirebaseIdToken(context: Context, webClientId: String): String {
    val googleIdToken = requestGoogleIdToken(context, webClientId)
    return withContext(Dispatchers.IO) {
        try {
            val auth = FirebaseAuth.getInstance()
            val credential = GoogleAuthProvider.getCredential(googleIdToken, null)
            val result = Tasks.await(auth.signInWithCredential(credential))
            val user = result.user ?: throw IllegalStateException("Akun Firebase tidak tersedia.")
            Tasks.await(user.getIdToken(false)).token
                ?: throw IllegalStateException("ID token Firebase tidak tersedia.")
        } catch (e: IllegalStateException) {
            throw e
        } catch (e: Exception) {
            throw IllegalStateException("Gagal masuk dengan Google. Coba lagi.")
        }
    }
}

// Pemisah "atau" dengan garis di kedua sisi, sebelum tombol Google.
@Composable
internal fun AuthDivider(label: String = "atau") {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        HorizontalDivider(modifier = Modifier.weight(1f))
        Text(
            text = label,
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        HorizontalDivider(modifier = Modifier.weight(1f))
    }
}

// Tombol "Lanjutkan dengan Google" gaya outline putih, penuh lebar.
@Composable
internal fun GoogleSignInButton(loading: Boolean, onClick: () -> Unit) {
    OutlinedButton(
        onClick = onClick,
        enabled = !loading,
        shape = RoundedCornerShape(16.dp),
        border = BorderStroke(1.dp, MaterialTheme.colorScheme.outline),
        modifier = Modifier
            .fillMaxWidth()
            .height(52.dp),
    ) {
        Text(
            text = "Lanjutkan dengan Google",
            style = MaterialTheme.typography.titleMedium,
            fontWeight = FontWeight.SemiBold,
            color = MaterialTheme.colorScheme.onSurface,
        )
    }
}
