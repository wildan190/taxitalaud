package com.jetamp.taxitalaud.ui.auth

import androidx.compose.animation.Crossfade
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.tween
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
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.Person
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
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.jetamp.taxitalaud.BuildConfig
import com.jetamp.taxitalaud.ui.components.BrandLogo
import com.jetamp.taxitalaud.ui.components.MessageBanner
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.ui.theme.OrangeLight
import kotlinx.coroutines.launch

private val AuthTabs = listOf("Masuk", "Daftar")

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
    var canServeDelivery by remember { mutableStateOf(false) }

    // Dipakai untuk memulai alur Google Sign-In (Credential Manager) dari UI.
    val scope = rememberCoroutineScope()
    val context = LocalContext.current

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
                                canServeDelivery = canServeDelivery,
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
                                onCanServeDeliveryChange = { canServeDelivery = it },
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
                                            canServeDelivery = canServeDelivery,
                                        ),
                                    )
                                },
                            )
                        }
                    }

                    // Login/daftar penumpang lewat Google. Disembunyikan saat
                    // pendaftaran driver karena Google hanya untuk penumpang.
                    if (tab == 0 || !asDriver) {
                        Spacer(Modifier.height(18.dp))
                        AuthDivider()
                        Spacer(Modifier.height(14.dp))
                        GoogleSignInButton(
                            loading = state.loading,
                            onClick = {
                                scope.launch {
                                    runCatching {
                                        requestFirebaseIdToken(context, BuildConfig.GOOGLE_WEB_CLIENT_ID)
                                    }
                                        .onSuccess { viewModel.loginWithGoogle(it) }
                                        .onFailure {
                                            viewModel.reportError(
                                                it.message ?: "Gagal login dengan Google.",
                                            )
                                        }
                                }
                            },
                        )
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
// Dipakai untuk memilih mode Masuk/Daftar.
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

// Kolom isian standar: label, ikon kiri, dan opsi tampilkan/sembunyikan sandi.
@Composable
internal fun TalaudField(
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
internal fun PrimaryButton(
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
internal fun SwitchAuthPrompt(prompt: String, action: String, onClick: () -> Unit) {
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
