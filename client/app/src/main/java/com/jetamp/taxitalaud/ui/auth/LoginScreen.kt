package com.jetamp.taxitalaud.ui.auth

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.PrimaryTabRow
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Tab
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.jetamp.taxitalaud.ui.components.MessageBanner

// Layar masuk: login email/telepon + kata sandi, atau login lewat OTP telepon.
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun LoginScreen(viewModel: AuthViewModel) {
    val state by viewModel.state.collectAsStateWithLifecycle()

    var mode by remember { mutableIntStateOf(0) }
    var login by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var phone by remember { mutableStateOf("") }
    var code by remember { mutableStateOf("") }

    Scaffold { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
                .verticalScroll(rememberScrollState())
                .padding(24.dp),
        ) {
            Spacer(Modifier.height(24.dp))
            Text(
                text = "Taxi Talaud",
                style = MaterialTheme.typography.headlineMedium,
                fontWeight = FontWeight.Bold,
                color = MaterialTheme.colorScheme.primary,
            )
            Spacer(Modifier.height(4.dp))
            Text(
                text = "Taksi & ojek antar-pulau Kabupaten Kepulauan Talaud.",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Spacer(Modifier.height(24.dp))

            PrimaryTabRow(selectedTabIndex = mode) {
                Tab(
                    selected = mode == 0,
                    onClick = {
                        mode = 0
                        viewModel.dismissMessages()
                    },
                    text = { Text("Email / Sandi") },
                )
                Tab(
                    selected = mode == 1,
                    onClick = {
                        mode = 1
                        viewModel.dismissMessages()
                    },
                    text = { Text("OTP Telepon") },
                )
            }
            Spacer(Modifier.height(20.dp))

            state.error?.let {
                MessageBanner(message = it, isError = true, onDismiss = viewModel::dismissMessages)
                Spacer(Modifier.height(12.dp))
            }
            state.info?.let {
                MessageBanner(message = it, isError = false, onDismiss = viewModel::dismissMessages)
                Spacer(Modifier.height(12.dp))
            }

            if (mode == 0) {
                PasswordLoginForm(
                    login = login,
                    password = password,
                    loading = state.loading,
                    onLoginChange = { login = it },
                    onPasswordChange = { password = it },
                    onSubmit = { viewModel.login(login, password) },
                )
            } else {
                OtpLoginForm(
                    phone = phone,
                    code = code,
                    otpPhone = state.otpPhone,
                    loading = state.loading,
                    onPhoneChange = { phone = it },
                    onCodeChange = { code = it },
                    onRequest = { viewModel.requestOtp(phone) },
                    onVerify = { viewModel.verifyOtp(code) },
                    onCancel = { viewModel.cancelOtp() },
                )
            }
        }
    }
}

@Composable
private fun PasswordLoginForm(
    login: String,
    password: String,
    loading: Boolean,
    onLoginChange: (String) -> Unit,
    onPasswordChange: (String) -> Unit,
    onSubmit: () -> Unit,
) {
    Column {
        OutlinedTextField(
            value = login,
            onValueChange = onLoginChange,
            label = { Text("Email atau nomor telepon") },
            singleLine = true,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email),
            modifier = Modifier.fillMaxWidth(),
        )
        Spacer(Modifier.height(12.dp))
        OutlinedTextField(
            value = password,
            onValueChange = onPasswordChange,
            label = { Text("Kata sandi") },
            singleLine = true,
            visualTransformation = PasswordVisualTransformation(),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
            modifier = Modifier.fillMaxWidth(),
        )
        Spacer(Modifier.height(20.dp))
        Button(
            onClick = onSubmit,
            enabled = !loading,
            modifier = Modifier.fillMaxWidth(),
        ) {
            if (loading) {
                CircularProgressIndicator(modifier = Modifier.height(18.dp), strokeWidth = 2.dp)
            } else {
                Text("Masuk")
            }
        }
    }
}

@Composable
private fun OtpLoginForm(
    phone: String,
    code: String,
    otpPhone: String?,
    loading: Boolean,
    onPhoneChange: (String) -> Unit,
    onCodeChange: (String) -> Unit,
    onRequest: () -> Unit,
    onVerify: () -> Unit,
    onCancel: () -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        OutlinedTextField(
            value = otpPhone ?: phone,
            onValueChange = onPhoneChange,
            label = { Text("Nomor telepon (mis. +62812xxxxxxx)") },
            singleLine = true,
            enabled = otpPhone == null,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone),
            modifier = Modifier.fillMaxWidth(),
        )

        if (otpPhone == null) {
            Button(
                onClick = onRequest,
                enabled = !loading,
                modifier = Modifier.fillMaxWidth(),
            ) {
                Text(if (loading) "Mengirim..." else "Kirim kode OTP")
            }
        } else {
            OutlinedTextField(
                value = code,
                onValueChange = onCodeChange,
                label = { Text("Kode OTP 6 digit") },
                singleLine = true,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.NumberPassword),
                modifier = Modifier.fillMaxWidth(),
            )
            Button(
                onClick = onVerify,
                enabled = !loading,
                modifier = Modifier.fillMaxWidth(),
            ) {
                Text(if (loading) "Memverifikasi..." else "Verifikasi & Masuk")
            }
            OutlinedButton(
                onClick = onCancel,
                enabled = !loading,
                modifier = Modifier.fillMaxWidth(),
            ) {
                Text("Ganti nomor")
            }
        }
    }
}
