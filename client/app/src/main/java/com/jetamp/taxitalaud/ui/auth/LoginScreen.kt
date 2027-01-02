package com.jetamp.taxitalaud.ui.auth

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.PrimaryTabRow
import androidx.compose.material3.Surface
import androidx.compose.material3.Tab
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.jetamp.taxitalaud.ui.components.BrandLogo
import com.jetamp.taxitalaud.ui.components.MessageBanner
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.ui.theme.OrangeLight

// Layar masuk: hero oranye bermerek logo, lalu kartu putih berisi tab
// login email/sandi atau login lewat OTP telepon.
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun LoginScreen(viewModel: AuthViewModel) {
    val state by viewModel.state.collectAsStateWithLifecycle()

    var mode by remember { mutableIntStateOf(0) }
    var login by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var phone by remember { mutableStateOf("") }
    var code by remember { mutableStateOf("") }
    var fullName by remember { mutableStateOf("") }
    var email by remember { mutableStateOf("") }
    var confirmPassword by remember { mutableStateOf("") }
    var asDriver by remember { mutableStateOf(false) }
    var licenseNumber by remember { mutableStateOf("") }
    var vehicleType by remember { mutableStateOf("TAXI") }
    var vehiclePlate by remember { mutableStateOf("") }
    var vehicleBrand by remember { mutableStateOf("") }
    var vehicleColor by remember { mutableStateOf("") }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Brush.verticalGradient(listOf(OrangeLight, Orange))),
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .statusBarsPadding()
                // imePadding diletakkan di kontainer luar (bukan di dalam kolom
                // yang scroll) supaya area kartu benar-benar menyusut saat
                // keyboard muncul, sehingga field isian tidak tertutup.
                .imePadding(),
        ) {
            LoginHero()

            Surface(
                modifier = Modifier
                    .fillMaxWidth()
                    .weight(1f),
                shape = RoundedCornerShape(topStart = 28.dp, topEnd = 28.dp),
                color = MaterialTheme.colorScheme.surface,
            ) {
                Column(
                    modifier = Modifier
                        .fillMaxSize()
                        .verticalScroll(rememberScrollState())
                        .padding(horizontal = 24.dp, vertical = 24.dp)
                        .navigationBarsPadding(),
                ) {
                    Text(
                        text = if (mode == 2) "Buat akun baru" else "Masuk ke akun",
                        style = MaterialTheme.typography.titleLarge,
                    )
                    Spacer(Modifier.height(6.dp))
                    Text(
                        text = if (mode == 2) {
                            "Daftar dengan nama, email, dan nomor telepon Anda."
                        } else {
                            "Pesan taksi & ojek di Kepulauan Talaud. Pilih cara masuk yang Anda inginkan."
                        },
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Spacer(Modifier.height(20.dp))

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
                        Tab(
                            selected = mode == 2,
                            onClick = {
                                mode = 2
                                viewModel.dismissMessages()
                            },
                            text = { Text("Daftar") },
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

                    when (mode) {
                        0 -> PasswordLoginForm(
                            login = login,
                            password = password,
                            loading = state.loading,
                            onLoginChange = { login = it },
                            onPasswordChange = { password = it },
                            onSubmit = { viewModel.login(login, password) },
                        )
                        1 -> OtpLoginForm(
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
                        else -> RegisterForm(
                            fullName = fullName,
                            email = email,
                            phone = phone,
                            password = password,
                            confirmPassword = confirmPassword,
                            asDriver = asDriver,
                            licenseNumber = licenseNumber,
                            vehicleType = vehicleType,
                            vehiclePlate = vehiclePlate,
                            vehicleBrand = vehicleBrand,
                            vehicleColor = vehicleColor,
                            loading = state.loading,
                            onFullNameChange = { fullName = it },
                            onEmailChange = { email = it },
                            onPhoneChange = { phone = it },
                            onPasswordChange = { password = it },
                            onConfirmPasswordChange = { confirmPassword = it },
                            onRoleChange = { asDriver = it },
                            onLicenseNumberChange = { licenseNumber = it },
                            onVehicleTypeChange = { vehicleType = it },
                            onVehiclePlateChange = { vehiclePlate = it },
                            onVehicleBrandChange = { vehicleBrand = it },
                            onVehicleColorChange = { vehicleColor = it },
                            onSubmit = {
                                viewModel.register(
                                    RegisterInput(
                                        fullName = fullName,
                                        email = email,
                                        phone = phone,
                                        password = password,
                                        confirmPassword = confirmPassword,
                                        asDriver = asDriver,
                                        licenseNumber = licenseNumber,
                                        vehicleType = vehicleType,
                                        vehiclePlate = vehiclePlate,
                                        vehicleBrand = vehicleBrand,
                                        vehicleColor = vehicleColor,
                                    ),
                                )
                            },
                        )
                    }
                    Spacer(Modifier.height(16.dp))
                }
            }
        }
    }
}

// Bagian atas layar masuk: logo aplikasi dan slogan.
@Composable
private fun LoginHero() {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 24.dp, vertical = 28.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        BrandLogo(size = 96.dp)
        Spacer(Modifier.height(16.dp))
        Text(
            text = "Taxi Talaud",
            style = MaterialTheme.typography.headlineMedium,
            color = Color.White,
        )
        Spacer(Modifier.height(6.dp))
        Text(
            text = "Taksi & ojek antar-pulau Kabupaten Kepulauan Talaud.",
            style = MaterialTheme.typography.bodyMedium,
            color = Color.White.copy(alpha = 0.92f),
            textAlign = TextAlign.Center,
        )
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
            shape = MaterialTheme.shapes.medium,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email),
            modifier = Modifier.fillMaxWidth(),
        )
        Spacer(Modifier.height(12.dp))
        OutlinedTextField(
            value = password,
            onValueChange = onPasswordChange,
            label = { Text("Kata sandi") },
            singleLine = true,
            shape = MaterialTheme.shapes.medium,
            visualTransformation = PasswordVisualTransformation(),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
            modifier = Modifier.fillMaxWidth(),
        )
        Spacer(Modifier.height(20.dp))
        Button(
            onClick = onSubmit,
            enabled = !loading,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier
                .fillMaxWidth()
                .height(52.dp),
        ) {
            Text(if (loading) "Memproses…" else "Masuk", fontWeight = FontWeight.SemiBold)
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
            shape = MaterialTheme.shapes.medium,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone),
            modifier = Modifier.fillMaxWidth(),
        )

        if (otpPhone == null) {
            Button(
                onClick = onRequest,
                enabled = !loading,
                shape = MaterialTheme.shapes.medium,
                modifier = Modifier
                    .fillMaxWidth()
                    .height(52.dp),
            ) {
                Text(if (loading) "Mengirim…" else "Kirim kode OTP", fontWeight = FontWeight.SemiBold)
            }
        } else {
            OutlinedTextField(
                value = code,
                onValueChange = onCodeChange,
                label = { Text("Kode OTP 6 digit") },
                singleLine = true,
                shape = MaterialTheme.shapes.medium,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.NumberPassword),
                modifier = Modifier.fillMaxWidth(),
            )
            Button(
                onClick = onVerify,
                enabled = !loading,
                shape = MaterialTheme.shapes.medium,
                modifier = Modifier
                    .fillMaxWidth()
                    .height(52.dp),
            ) {
                Text(if (loading) "Memverifikasi…" else "Verifikasi & Masuk", fontWeight = FontWeight.SemiBold)
            }
            OutlinedButton(
                onClick = onCancel,
                enabled = !loading,
                shape = MaterialTheme.shapes.medium,
                modifier = Modifier
                    .fillMaxWidth()
                    .height(52.dp),
            ) {
                Text("Ganti nomor")
            }
        }
    }
}

// Formulir pendaftaran akun: pilih peran Penumpang/Driver, isi data akun, dan
// (bila Driver) data kendaraan. Server langsung menerbitkan sesi setelah sukses.
@Composable
private fun RegisterForm(
    fullName: String,
    email: String,
    phone: String,
    password: String,
    confirmPassword: String,
    asDriver: Boolean,
    licenseNumber: String,
    vehicleType: String,
    vehiclePlate: String,
    vehicleBrand: String,
    vehicleColor: String,
    loading: Boolean,
    onFullNameChange: (String) -> Unit,
    onEmailChange: (String) -> Unit,
    onPhoneChange: (String) -> Unit,
    onPasswordChange: (String) -> Unit,
    onConfirmPasswordChange: (String) -> Unit,
    onRoleChange: (Boolean) -> Unit,
    onLicenseNumberChange: (String) -> Unit,
    onVehicleTypeChange: (String) -> Unit,
    onVehiclePlateChange: (String) -> Unit,
    onVehicleBrandChange: (String) -> Unit,
    onVehicleColorChange: (String) -> Unit,
    onSubmit: () -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text(
            text = "Daftar sebagai",
            style = MaterialTheme.typography.labelLarge,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            FilterChip(
                selected = !asDriver,
                onClick = { onRoleChange(false) },
                label = { Text("Penumpang") },
            )
            FilterChip(
                selected = asDriver,
                onClick = { onRoleChange(true) },
                label = { Text("Driver") },
            )
        }
        OutlinedTextField(
            value = fullName,
            onValueChange = onFullNameChange,
            label = { Text("Nama lengkap") },
            singleLine = true,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier.fillMaxWidth(),
        )
        OutlinedTextField(
            value = email,
            onValueChange = onEmailChange,
            label = { Text("Email") },
            singleLine = true,
            shape = MaterialTheme.shapes.medium,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email),
            modifier = Modifier.fillMaxWidth(),
        )
        OutlinedTextField(
            value = phone,
            onValueChange = onPhoneChange,
            label = { Text("Nomor telepon (mis. +62812xxxxxxx)") },
            singleLine = true,
            shape = MaterialTheme.shapes.medium,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone),
            modifier = Modifier.fillMaxWidth(),
        )
        OutlinedTextField(
            value = password,
            onValueChange = onPasswordChange,
            label = { Text("Kata sandi (minimal 8 karakter)") },
            singleLine = true,
            shape = MaterialTheme.shapes.medium,
            visualTransformation = PasswordVisualTransformation(),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
            modifier = Modifier.fillMaxWidth(),
        )
        OutlinedTextField(
            value = confirmPassword,
            onValueChange = onConfirmPasswordChange,
            label = { Text("Konfirmasi kata sandi") },
            singleLine = true,
            shape = MaterialTheme.shapes.medium,
            visualTransformation = PasswordVisualTransformation(),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
            modifier = Modifier.fillMaxWidth(),
        )
        if (asDriver) {
            Text(
                text = "Data kendaraan",
                style = MaterialTheme.typography.labelLarge,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                FilterChip(
                    selected = vehicleType == "TAXI",
                    onClick = { onVehicleTypeChange("TAXI") },
                    label = { Text("Taksi") },
                )
                FilterChip(
                    selected = vehicleType == "OJEK",
                    onClick = { onVehicleTypeChange("OJEK") },
                    label = { Text("Ojek") },
                )
            }
            OutlinedTextField(
                value = licenseNumber,
                onValueChange = onLicenseNumberChange,
                label = { Text("Nomor SIM") },
                singleLine = true,
                shape = MaterialTheme.shapes.medium,
                modifier = Modifier.fillMaxWidth(),
            )
            OutlinedTextField(
                value = vehiclePlate,
                onValueChange = onVehiclePlateChange,
                label = { Text("Plat kendaraan (mis. DB 1234 XX)") },
                singleLine = true,
                shape = MaterialTheme.shapes.medium,
                modifier = Modifier.fillMaxWidth(),
            )
            OutlinedTextField(
                value = vehicleBrand,
                onValueChange = onVehicleBrandChange,
                label = { Text("Merek kendaraan (opsional)") },
                singleLine = true,
                shape = MaterialTheme.shapes.medium,
                modifier = Modifier.fillMaxWidth(),
            )
            OutlinedTextField(
                value = vehicleColor,
                onValueChange = onVehicleColorChange,
                label = { Text("Warna kendaraan (opsional)") },
                singleLine = true,
                shape = MaterialTheme.shapes.medium,
                modifier = Modifier.fillMaxWidth(),
            )
            Text(
                text = "Akun driver akan berstatus menunggu verifikasi admin sebelum bisa menerima order.",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        Button(
            onClick = onSubmit,
            enabled = !loading,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier
                .fillMaxWidth()
                .height(52.dp),
        ) {
            Text(if (loading) "Mendaftar…" else "Daftar", fontWeight = FontWeight.SemiBold)
        }
    }
}
