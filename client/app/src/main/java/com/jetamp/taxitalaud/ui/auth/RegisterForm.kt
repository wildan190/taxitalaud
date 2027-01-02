package com.jetamp.taxitalaud.ui.auth

import androidx.compose.animation.animateColorAsState
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Badge
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.DirectionsCar
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.LocalShipping
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.MailOutline
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Phone
import androidx.compose.material.icons.filled.TwoWheeler
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.ui.theme.OrangeOnSoft
import com.jetamp.taxitalaud.ui.theme.OrangeSoft

// Kategori kendaraan driver: pasangan nilai (dikirim ke server) + label tampil.
private val VehicleCategories = listOf(
    "TAXI" to "Taksi",
    "OJEK" to "Ojek",
    "TAKSI_XL" to "Taksi XL",
    "TAKSI_LAUT" to "Taksi Laut",
    "CHARTER_LAUT" to "Charter Kapal",
)

// Formulir pendaftaran: pilih peran Penumpang/Driver, isi data akun, lalu
// (bila Driver) lengkapi kategori kendaraan. Kategori yang dipilih menentukan
// jenis layanan yang bisa dilayani driver: Taksi, Ojek, Taksi XL, Taksi Laut,
// dan Charter Kapal. Driver juga dapat menyalakan opsi "bisa melayani GoKirim"
// untuk menerima order antar paket.
@Composable
internal fun RegisterForm(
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
    canServeDelivery: Boolean,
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
    onCanServeDeliveryChange: (Boolean) -> Unit,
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

    // Kategori air memakai data perahu sehingga label isiannya menyesuaikan.
    val isBoat = vehicleType == "TAKSI_LAUT" || vehicleType == "CHARTER_LAUT"
    val plateLabel = if (isBoat) "Nomor/kode perahu" else "Plat kendaraan"
    val plateExample = if (isBoat) "SB-1200-A" else "DB 1234 XX"
    val brandLabel = if (isBoat) "Nama/jenis perahu (opsional)" else "Merek kendaraan (opsional)"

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
            SectionLabel("Kategori kendaraan")
            Spacer(Modifier.height(10.dp))
            VehicleTypePicker(selected = vehicleType, onSelect = onVehicleTypeChange)

            Spacer(Modifier.height(18.dp))
            SectionLabel("Data kendaraan")
            Spacer(Modifier.height(10.dp))
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                TalaudField(
                    value = licenseNumber,
                    onValueChange = onLicenseNumberChange,
                    label = "Nomor SIM",
                    leadingIcon = Icons.Filled.Badge,
                )
                TalaudField(
                    value = vehiclePlate,
                    onValueChange = onVehiclePlateChange,
                    label = plateLabel,
                    leadingIcon = Icons.Filled.DirectionsCar,
                    supportingText = "Contoh: $plateExample",
                )
                TalaudField(
                    value = vehicleBrand,
                    onValueChange = onVehicleBrandChange,
                    label = brandLabel,
                    leadingIcon = Icons.Filled.DirectionsCar,
                )
                TalaudField(
                    value = vehicleColor,
                    onValueChange = onVehicleColorChange,
                    label = "Warna kendaraan (opsional)",
                    leadingIcon = Icons.Filled.TwoWheeler,
                )
            }

            Spacer(Modifier.height(16.dp))
            DeliveryToggle(checked = canServeDelivery, onToggle = onCanServeDeliveryChange)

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

// Pemilih kategori kendaraan driver sebagai kisi dua kolom. Tiap kategori
// menentukan jenis layanan yang bisa diterima driver.
@Composable
private fun VehicleTypePicker(selected: String, onSelect: (String) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        VehicleCategories.chunked(2).forEach { row ->
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                row.forEach { (value, label) ->
                    VehicleTypeChip(
                        label = label,
                        selected = selected == value,
                        onClick = { onSelect(value) },
                        modifier = Modifier.weight(1f),
                    )
                }
                // Isi sisa lebar bila baris terakhir hanya berisi satu kategori.
                if (row.size == 1) Spacer(Modifier.weight(1f))
            }
        }
    }
}

@Composable
private fun VehicleTypeChip(
    label: String,
    selected: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val border by animateColorAsState(
        targetValue = if (selected) {
            MaterialTheme.colorScheme.primary
        } else {
            MaterialTheme.colorScheme.outlineVariant
        },
        label = "vehicle-border",
    )
    val container by animateColorAsState(
        targetValue = if (selected) {
            MaterialTheme.colorScheme.primaryContainer
        } else {
            MaterialTheme.colorScheme.surface
        },
        label = "vehicle-container",
    )
    Surface(
        shape = RoundedCornerShape(14.dp),
        color = container,
        border = BorderStroke(if (selected) 1.5.dp else 1.dp, border),
        modifier = modifier.clickable(onClick = onClick),
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 12.dp, vertical = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(
                text = label,
                style = MaterialTheme.typography.labelLarge,
                fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal,
                color = if (selected) {
                    MaterialTheme.colorScheme.onPrimaryContainer
                } else {
                    MaterialTheme.colorScheme.onSurfaceVariant
                },
                modifier = Modifier.weight(1f),
            )
            if (selected) {
                Icon(
                    imageVector = Icons.Filled.Check,
                    contentDescription = null,
                    tint = MaterialTheme.colorScheme.primary,
                    modifier = Modifier.size(16.dp),
                )
            }
        }
    }
}

// Sakelar opsi driver bersedia menerima order GoKirim (antar paket).
@Composable
private fun DeliveryToggle(checked: Boolean, onToggle: (Boolean) -> Unit) {
    Surface(
        shape = RoundedCornerShape(16.dp),
        color = if (checked) OrangeSoft else MaterialTheme.colorScheme.surfaceVariant,
        border = BorderStroke(
            1.dp,
            if (checked) OrangeOnSoft.copy(alpha = 0.35f) else MaterialTheme.colorScheme.outlineVariant,
        ),
        modifier = Modifier
            .fillMaxWidth()
            .clickable { onToggle(!checked) },
    ) {
        Row(
            modifier = Modifier.padding(start = 14.dp, end = 8.dp, top = 8.dp, bottom = 8.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(
                imageVector = Icons.Filled.LocalShipping,
                contentDescription = null,
                tint = if (checked) OrangeOnSoft else MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.size(22.dp),
            )
            Spacer(Modifier.width(12.dp))
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    text = "Bisa melayani GoKirim",
                    style = MaterialTheme.typography.titleSmall,
                    color = MaterialTheme.colorScheme.onSurface,
                )
                Text(
                    text = "Terima order antar paket di samping angkutan orang.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            Spacer(Modifier.width(8.dp))
            Switch(checked = checked, onCheckedChange = onToggle)
        }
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
