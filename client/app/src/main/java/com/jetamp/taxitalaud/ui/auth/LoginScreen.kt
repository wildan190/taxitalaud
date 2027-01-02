package com.jetamp.taxitalaud.ui.auth

import androidx.compose.animation.Crossfade
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Badge
import androidx.compose.material.icons.filled.DirectionsCar
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.MailOutline
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Phone
import androidx.compose.material.icons.filled.TwoWheeler
import androidx.compose.material.icons.filled.Visibility
import androidx.compose.material.icons.filled.VisibilityOff
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.jetamp.taxitalaud.ui.components.BrandLogo
import com.jetamp.taxitalaud.ui.components.MessageBanner
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.ui.theme.OrangeLight
import com.jetamp.taxitalaud.ui.theme.OrangeOnSoft
import com.jetamp.taxitalaud.ui.theme.OrangeSoft

private val AuthTabs = listOf("Masuk", "Daftar")
private val VehicleTypes = listOf("Taksi", "Ojek")

// Layar masuk: hero oranye bermerek logo, lalu lembar putih berisi pemilih
// mode (Masuk / Daftar). Masuk memakai email atau nomor telepon + kata sandi;
// pendaftaran bisa sebagai penumpang atau driver.
@Composable
fun LoginScreen(viewModel: AuthViewModel) {
    val state by viewModel.state.collectAsStateWithLifecycle()

    // 0 = Masuk, 1 = Daftar.
    var tab by remember { mutableIntStateOf(0) }
    var login by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var fullName by remember { mutableStateOf("") }
    var email by remember { mutableStateOf("") }
    var phone by remember { mutableStateOf("") }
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
                // imePadding di kontainer luar (bukan di dalam kolom scroll) agar
                // lembar benar-benar menyusut saat keyboard muncul.
                .imePadding(),
        ) {
            AuthHero()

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
                        .padding(horizontal = 22.dp, vertical = 20.dp)
                        .navigationBarsPadding(),
                ) {
                    SegmentedSwitch(
                        options = AuthTabs,
                        selectedIndex = tab,
                        onSelect = {
                            tab = it
                            viewModel.dismissMessages()
                        },
                    )

                    state.error?.let {
                        Spacer(Modifier.height(16.dp))
                        MessageBanner(message = it, isError = true, onDismiss = viewModel::dismissMessages)
                    }
                    state.info?.let {
                        Spacer(Modifier.height(16.dp))
                        MessageBanner(message = it, isError = false, onDismiss = viewModel::dismissMessages)
                    }

                    Spacer(Modifier.height(20.dp))

                    Crossfade(targetState = tab, animationSpec = tween(200), label = "auth-tab") { current ->
                        if (current == 0) {
                            PasswordLoginForm(
                                login = login,
                                password = password,
                                loading = state.loading,
                                onLoginChange = { login = it },
                                onPasswordChange = { password = it },
                                onSubmit = { viewModel.login(login.trim(), password) },
                                onGoRegister = {
                                    tab = 1
                                    viewModel.dismissMessages()
                                },
                            )
                        } else {
                            RegisterForm(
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
                                onGoLogin = {
                                    tab = 0
                                    viewModel.dismissMessages()
                                },
                                onSubmit = {
                                    viewModel.register(
                                        RegisterInput(
                                            fullName = fullName.trim(),
                                            email = email.trim(),
                                            phone = phone.trim(),
                                            password = password,
                                            confirmPassword = confirmPassword,
                                            asDriver = asDriver,
                                            licenseNumber = licenseNumber.trim(),
                                            vehicleType = vehicleType,
                                            vehiclePlate = vehiclePlate.trim(),
                                            vehicleBrand = vehicleBrand.trim(),
                                            vehicleColor = vehicleColor.trim(),
                                        ),
                                    )
                                },
                            )
                        }
                    }
                }
            }
        }
    }
}

// Bagian atas layar: logo di tile putih, nama aplikasi, dan slogan singkat.
@Composable
private fun AuthHero() {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 24.dp, vertical = 22.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Surface(
            shape = RoundedCornerShape(22.dp),
            color = Color.White,
            shadowElevation = 8.dp,
        ) {
            BrandLogo(size = 64.dp, modifier = Modifier.padding(7.dp))
        }
        Spacer(Modifier.height(12.dp))
        Text(
            text = "Taxi Talaud",
            style = MaterialTheme.typography.headlineSmall,
            color = Color.White,
        )
        Spacer(Modifier.height(4.dp))
        Text(
            text = "Taksi & ojek antar-pulau Kepulauan Talaud",
            style = MaterialTheme.typography.bodySmall,
            color = Color.White.copy(alpha = 0.9f),
            textAlign = TextAlign.Center,
        )
    }
}

// Pemilih dua mode berbentuk pil dengan indikator yang bergeser halus.
// Dipakai untuk Masuk/Daftar dan juga Taksi/Ojek.
@Composable
private fun SegmentedSwitch(
    options: List<String>,
    selectedIndex: Int,
    onSelect: (Int) -> Unit,
    modifier: Modifier = Modifier,
    itemHeight: Dp = 44.dp,
) {
    Surface(
        modifier = modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        color = MaterialTheme.colorScheme.surfaceVariant,
    ) {
        BoxWithConstraints(modifier = Modifier.padding(4.dp)) {
            val itemWidth = maxWidth / options.size
            val offsetX by animateDpAsState(
                targetValue = itemWidth * selectedIndex,
                animationSpec = tween(durationMillis = 220),
                label = "segmen",
            )
            Box(
                modifier = Modifier
                    .offset(x = offsetX)
                    .width(itemWidth)
                    .height(itemHeight)
                    .shadow(2.dp, RoundedCornerShape(12.dp))
                    .clip(RoundedCornerShape(12.dp))
                    .background(MaterialTheme.colorScheme.surface),
            )
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(itemHeight),
            ) {
                options.forEachIndexed { index, label ->
                    val selected = index == selectedIndex
                    Box(
                        modifier = Modifier
                            .weight(1f)
                            .fillMaxHeight()
                            .clip(RoundedCornerShape(12.dp))
                            .clickable(
                                interactionSource = remember { MutableInteractionSource() },
                                indication = null,
                            ) { onSelect(index) },
                        contentAlignment = Alignment.Center,
                    ) {
                        Text(
                            text = label,
                            style = MaterialTheme.typography.labelLarge,
                            fontWeight = FontWeight.SemiBold,
                            color = if (selected) {
                                MaterialTheme.colorScheme.primary
                            } else {
                                MaterialTheme.colorScheme.onSurfaceVariant
                            },
                        )
                    }
                }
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
    onGoRegister: () -> Unit,
) {
    Column {
        Text("Selamat datang kembali", style = MaterialTheme.typography.titleLarge)
        Spacer(Modifier.height(4.dp))
        Text(
            text = "Masuk dengan email atau nomor telepon terdaftar.",
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Spacer(Modifier.height(18.dp))

        Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
            TalaudField(
                value = login,
                onValueChange = onLoginChange,
                label = "Email atau nomor telepon",
                leadingIcon = Icons.Filled.Person,
                keyboardType = KeyboardType.Email,
            )
            TalaudField(
                value = password,
                onValueChange = onPasswordChange,
                label = "Kata sandi",
                leadingIcon = Icons.Filled.Lock,
                keyboardType = KeyboardType.Password,
                imeAction = ImeAction.Done,
                isPassword = true,
                onImeAction = onSubmit,
            )
        }

        Spacer(Modifier.height(22.dp))
        PrimaryButton(text = "Masuk", loadingText = "Memproses…", loading = loading, onClick = onSubmit)
        Spacer(Modifier.height(14.dp))
        SwitchAuthPrompt(
            prompt = "Belum punya akun?",
            action = "Daftar sekarang",
            onClick = onGoRegister,
        )
    }
}

// Formulir pendaftaran: pilih peran Penumpang/Driver, isi data akun, dan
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
    onGoLogin: () -> Unit,
    onSubmit: () -> Unit,
) {
    // Validasi ringan langsung di UI agar pengguna dapat umpan balik cepat.
    val passwordHint = when {
        password.isEmpty() -> null
        password.length < 8 -> "Minimal 8 karakter"
        else -> null
    }
    val confirmHint = when {
        confirmPassword.isEmpty() -> null
        confirmPassword != password -> "Kata sandi tidak cocok"
        else -> null
    }

    Column {
        Text("Buat akun baru", style = MaterialTheme.typography.titleLarge)
        Spacer(Modifier.height(4.dp))
        Text(
            text = "Pilih jenis akun, lalu lengkapi data Anda.",
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )

        Spacer(Modifier.height(20.dp))
        SectionLabel("Daftar sebagai")
        Spacer(Modifier.height(10.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            RoleCard(
                selected = !asDriver,
                title = "Penumpang",
                subtitle = "Pesan taksi & ojek",
                icon = Icons.Filled.Person,
                onClick = { onRoleChange(false) },
                modifier = Modifier.weight(1f),
            )
            RoleCard(
                selected = asDriver,
                title = "Driver",
                subtitle = "Terima & antar order",
                icon = Icons.Filled.DirectionsCar,
                onClick = { onRoleChange(true) },
                modifier = Modifier.weight(1f),
            )
        }

        Spacer(Modifier.height(22.dp))
        SectionLabel("Data akun")
        Spacer(Modifier.height(10.dp))
        Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
            TalaudField(
                value = fullName,
                onValueChange = onFullNameChange,
                label = "Nama lengkap",
                leadingIcon = Icons.Filled.Person,
            )
            TalaudField(
                value = email,
                onValueChange = onEmailChange,
                label = "Email",
                leadingIcon = Icons.Filled.MailOutline,
                keyboardType = KeyboardType.Email,
            )
            TalaudField(
                value = phone,
                onValueChange = onPhoneChange,
                label = "Nomor telepon",
                leadingIcon = Icons.Filled.Phone,
                keyboardType = KeyboardType.Phone,
                supportingText = "Contoh: +62812xxxxxxx",
            )
            TalaudField(
                value = password,
                onValueChange = onPasswordChange,
                label = "Kata sandi",
                leadingIcon = Icons.Filled.Lock,
                keyboardType = KeyboardType.Password,
                isPassword = true,
                isError = passwordHint != null,
                supportingText = passwordHint ?: "Minimal 8 karakter",
            )
            TalaudField(
                value = confirmPassword,
                onValueChange = onConfirmPasswordChange,
                label = "Konfirmasi kata sandi",
                leadingIcon = Icons.Filled.Lock,
                keyboardType = KeyboardType.Password,
                imeAction = ImeAction.Done,
                isPassword = true,
                isError = confirmHint != null,
                supportingText = confirmHint,
                onImeAction = onSubmit,
            )
        }

        if (asDriver) {
            Spacer(Modifier.height(22.dp))
            SectionLabel("Data kendaraan")
            Spacer(Modifier.height(10.dp))
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                SegmentedSwitch(
                    options = VehicleTypes,
                    selectedIndex = if (vehicleType == "OJEK") 1 else 0,
                    onSelect = { onVehicleTypeChange(if (it == 1) "OJEK" else "TAXI") },
                    itemHeight = 42.dp,
                )
                TalaudField(
                    value = licenseNumber,
                    onValueChange = onLicenseNumberChange,
                    label = "Nomor SIM",
                    leadingIcon = Icons.Filled.Badge,
                )
                TalaudField(
                    value = vehiclePlate,
                    onValueChange = onVehiclePlateChange,
                    label = "Plat kendaraan",
                    leadingIcon = Icons.Filled.DirectionsCar,
                    supportingText = "Contoh: DB 1234 XX",
                )
                TalaudField(
                    value = vehicleBrand,
                    onValueChange = onVehicleBrandChange,
                    label = "Merek kendaraan (opsional)",
                    leadingIcon = Icons.Filled.DirectionsCar,
                )
                TalaudField(
                    value = vehicleColor,
                    onValueChange = onVehicleColorChange,
                    label = "Warna kendaraan (opsional)",
                    leadingIcon = Icons.Filled.TwoWheeler,
                )
            }
            Spacer(Modifier.height(12.dp))
            NoticeRow(
                text = "Akun driver menunggu verifikasi admin sebelum bisa mulai menerima order.",
            )
        }

        Spacer(Modifier.height(22.dp))
        PrimaryButton(text = "Daftar", loadingText = "Mendaftar…", loading = loading, onClick = onSubmit)
        Spacer(Modifier.height(14.dp))
        SwitchAuthPrompt(prompt = "Sudah punya akun?", action = "Masuk", onClick = onGoLogin)
    }
}

// Judul kecil dengan garis aksen oranye di kiri.
@Composable
private fun SectionLabel(text: String) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Box(
            modifier = Modifier
                .width(3.dp)
                .height(14.dp)
                .clip(RoundedCornerShape(2.dp))
                .background(MaterialTheme.colorScheme.primary),
        )
        Spacer(Modifier.width(8.dp))
        Text(
            text = text,
            style = MaterialTheme.typography.labelLarge,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

// Kartu pilihan peran; tersorot dengan latar & garis oranye saat dipilih.
@Composable
private fun RoleCard(
    selected: Boolean,
    title: String,
    subtitle: String,
    icon: ImageVector,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val border by animateColorAsState(
        targetValue = if (selected) {
            MaterialTheme.colorScheme.primary
        } else {
            MaterialTheme.colorScheme.outlineVariant
        },
        label = "role-border",
    )
    val container by animateColorAsState(
        targetValue = if (selected) {
            MaterialTheme.colorScheme.primaryContainer
        } else {
            MaterialTheme.colorScheme.surface
        },
        label = "role-container",
    )

    Surface(
        shape = RoundedCornerShape(16.dp),
        color = container,
        border = BorderStroke(if (selected) 1.5.dp else 1.dp, border),
        modifier = modifier.clickable(onClick = onClick),
    ) {
        Column(modifier = Modifier.padding(14.dp)) {
            Icon(
                imageVector = icon,
                contentDescription = null,
                tint = if (selected) {
                    MaterialTheme.colorScheme.primary
                } else {
                    MaterialTheme.colorScheme.onSurfaceVariant
                },
                modifier = Modifier.size(22.dp),
            )
            Spacer(Modifier.height(10.dp))
            Text(
                text = title,
                style = MaterialTheme.typography.titleMedium,
                color = MaterialTheme.colorScheme.onSurface,
            )
            Spacer(Modifier.height(2.dp))
            Text(
                text = subtitle,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

// Kolom isian standar: label, ikon kiri, dan opsi tampilkan/sembunyikan sandi.
@Composable
private fun TalaudField(
    value: String,
    onValueChange: (String) -> Unit,
    label: String,
    leadingIcon: ImageVector,
    modifier: Modifier = Modifier,
    keyboardType: KeyboardType = KeyboardType.Text,
    imeAction: ImeAction = ImeAction.Next,
    isPassword: Boolean = false,
    isError: Boolean = false,
    supportingText: String? = null,
    onImeAction: (() -> Unit)? = null,
) {
    var revealed by remember { mutableStateOf(false) }

    OutlinedTextField(
        value = value,
        onValueChange = onValueChange,
        label = { Text(label) },
        singleLine = true,
        isError = isError,
        shape = RoundedCornerShape(14.dp),
        leadingIcon = {
            Icon(imageVector = leadingIcon, contentDescription = null, modifier = Modifier.size(20.dp))
        },
        trailingIcon = if (isPassword) {
            {
                IconButton(onClick = { revealed = !revealed }) {
                    Icon(
                        imageVector = if (revealed) Icons.Filled.VisibilityOff else Icons.Filled.Visibility,
                        contentDescription = if (revealed) "Sembunyikan kata sandi" else "Tampilkan kata sandi",
                        modifier = Modifier.size(20.dp),
                    )
                }
            }
        } else {
            null
        },
        visualTransformation = if (isPassword && !revealed) {
            PasswordVisualTransformation()
        } else {
            VisualTransformation.None
        },
        keyboardOptions = KeyboardOptions(keyboardType = keyboardType, imeAction = imeAction),
        keyboardActions = if (onImeAction != null) {
            KeyboardActions(onDone = { onImeAction() })
        } else {
            KeyboardActions.Default
        },
        supportingText = if (supportingText != null) {
            @Composable { Text(supportingText) }
        } else {
            null
        },
        modifier = modifier.fillMaxWidth(),
    )
}

// Tombol utama penuh lebar, menampilkan indikator saat proses berjalan.
@Composable
private fun PrimaryButton(
    text: String,
    loadingText: String,
    loading: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Button(
        onClick = onClick,
        enabled = !loading,
        shape = RoundedCornerShape(16.dp),
        contentPadding = PaddingValues(horizontal = 20.dp, vertical = 14.dp),
        modifier = modifier
            .fillMaxWidth()
            .height(52.dp),
    ) {
        if (loading) {
            CircularProgressIndicator(
                modifier = Modifier.size(18.dp),
                strokeWidth = 2.dp,
                color = MaterialTheme.colorScheme.onPrimary,
            )
            Spacer(Modifier.width(10.dp))
        }
        Text(
            text = if (loading) loadingText else text,
            style = MaterialTheme.typography.titleMedium,
            fontWeight = FontWeight.SemiBold,
        )
    }
}

// Ajakan berpindah antar mode di bawah tombol utama.
@Composable
private fun SwitchAuthPrompt(prompt: String, action: String, onClick: () -> Unit) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.Center,
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            text = prompt,
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Spacer(Modifier.width(4.dp))
        Text(
            text = action,
            style = MaterialTheme.typography.labelLarge,
            color = MaterialTheme.colorScheme.primary,
            modifier = Modifier
                .clip(RoundedCornerShape(8.dp))
                .clickable(onClick = onClick)
                .padding(horizontal = 4.dp, vertical = 2.dp),
        )
    }
}

// Catatan informasi berlatar oranye lembut (mis. status verifikasi driver).
@Composable
private fun NoticeRow(text: String) {
    Surface(
        shape = RoundedCornerShape(14.dp),
        color = OrangeSoft,
        modifier = Modifier.fillMaxWidth(),
    ) {
        Row(
            modifier = Modifier.padding(12.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(
                imageVector = Icons.Filled.Info,
                contentDescription = null,
                tint = OrangeOnSoft,
                modifier = Modifier.size(18.dp),
            )
            Spacer(Modifier.width(10.dp))
            Text(
                text = text,
                style = MaterialTheme.typography.bodySmall,
                color = OrangeOnSoft,
            )
        }
    }
}
