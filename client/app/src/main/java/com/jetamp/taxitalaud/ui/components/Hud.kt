package com.jetamp.taxitalaud.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.Logout
import androidx.compose.material.icons.filled.AccountCircle
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.LocalTaxi
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.local.Session

private val OnlineDot = Color(0xFF0EA55B)
private val OfflineDot = Color(0xFF9CA3AF)

// Spanduk pesan yang dapat ditutup; dipakai untuk galat & info pada seluruh layar.
@Composable
fun MessageBanner(
    message: String,
    isError: Boolean,
    onDismiss: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val container = if (isError) {
        MaterialTheme.colorScheme.errorContainer
    } else {
        MaterialTheme.colorScheme.secondaryContainer
    }
    val content = if (isError) {
        MaterialTheme.colorScheme.onErrorContainer
    } else {
        MaterialTheme.colorScheme.onSecondaryContainer
    }

    Surface(
        color = container,
        shape = MaterialTheme.shapes.medium,
        modifier = modifier.fillMaxWidth(),
    ) {
        Row(
            modifier = Modifier.padding(start = 14.dp, top = 10.dp, bottom = 10.dp, end = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(
                imageVector = if (isError) Icons.Filled.Warning else Icons.Filled.Info,
                contentDescription = null,
                tint = content,
                modifier = Modifier.size(20.dp),
            )
            Spacer(Modifier.width(10.dp))
            Text(
                text = message,
                modifier = Modifier.weight(1f),
                color = content,
                style = MaterialTheme.typography.bodyMedium,
            )
            IconButton(onClick = onDismiss) {
                Icon(Icons.Filled.Close, contentDescription = "Tutup", tint = content)
            }
        }
    }
}

// Kartu bersjudul putih membulat dengan bayangan tipis untuk mengelompokkan isi.
@Composable
fun SectionCard(
    title: String,
    modifier: Modifier = Modifier,
    content: @Composable ColumnScope.() -> Unit,
) {
    Card(
        modifier = modifier.fillMaxWidth(),
        shape = MaterialTheme.shapes.large,
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Column(modifier = Modifier.padding(18.dp)) {
            Text(
                text = title,
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.Bold,
            )
            Spacer(Modifier.height(14.dp))
            content()
        }
    }
}

// Baris label + nilai (mis. jarak, tarif).
@Composable
fun KeyValueRow(
    label: String,
    value: String,
    modifier: Modifier = Modifier,
    emphasis: Boolean = false,
) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(vertical = 5.dp),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            text = label,
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Text(
            text = value,
            style = if (emphasis) MaterialTheme.typography.titleMedium else MaterialTheme.typography.bodyMedium,
            fontWeight = if (emphasis) FontWeight.Bold else FontWeight.Medium,
            color = if (emphasis) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurface,
        )
    }
}

// Lencana status berwarna.
@Composable
fun StatusPill(
    text: String,
    container: Color,
    contentColor: Color = Color.White,
    modifier: Modifier = Modifier,
) {
    Surface(color = container, shape = CircleShape, modifier = modifier) {
        Text(
            text = text,
            modifier = Modifier.padding(horizontal = 12.dp, vertical = 6.dp),
            style = MaterialTheme.typography.labelMedium,
            color = contentColor,
            fontWeight = FontWeight.SemiBold,
        )
    }
}

// Indikator kecil status koneksi realtime.
@Composable
fun ConnectionDot(
    connected: Boolean,
    modifier: Modifier = Modifier,
    contentColor: Color = MaterialTheme.colorScheme.onSurfaceVariant,
) {
    Row(modifier = modifier, verticalAlignment = Alignment.CenterVertically) {
        Box(
            Modifier
                .size(8.dp)
                .clip(CircleShape)
                .background(if (connected) OnlineDot else OfflineDot),
        )
        Spacer(Modifier.width(6.dp))
        Text(
            text = if (connected) "Realtime aktif" else "Realtime terputus",
            style = MaterialTheme.typography.labelSmall,
            color = contentColor,
        )
    }
}

// Bilah atas oranye khas brand dengan menu akun (ganti peran & keluar).
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TalaudTopBar(
    title: String,
    session: Session,
    onSwitchRole: (String) -> Unit,
    onLogout: () -> Unit,
    connected: Boolean = false,
) {
    TopAppBar(
        colors = TopAppBarDefaults.topAppBarColors(
            containerColor = MaterialTheme.colorScheme.primary,
            titleContentColor = Color.White,
            actionIconContentColor = Color.White,
        ),
        title = {
            Column {
                Text(
                    text = title,
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold,
                )
                Text(
                    text = "Kepulauan Talaud · WITA",
                    style = MaterialTheme.typography.labelSmall,
                    color = Color.White.copy(alpha = 0.85f),
                )
            }
        },
        actions = {
            ConnectionDot(
                connected = connected,
                contentColor = Color.White.copy(alpha = 0.9f),
                modifier = Modifier.padding(end = 2.dp),
            )
            AccountMenu(
                session = session,
                onSwitchRole = onSwitchRole,
                onLogout = onLogout,
            )
        },
    )
}

// Menu akun: menampilkan nama, tombol ganti peran, dan keluar.
@Composable
fun AccountMenu(
    session: Session,
    onSwitchRole: (String) -> Unit,
    onLogout: () -> Unit,
) {
    var open by remember { mutableStateOf(false) }

    Box {
        IconButton(onClick = { open = true }) {
            Icon(Icons.Filled.AccountCircle, contentDescription = "Akun")
        }
        DropdownMenu(expanded = open, onDismissRequest = { open = false }) {
            DropdownMenuItem(
                text = {
                    Column {
                        Text(session.fullName.ifBlank { "Pengguna" }, fontWeight = FontWeight.SemiBold)
                        Text(
                            text = "Peran aktif: ${roleLabel(session.activeRole)}",
                            style = MaterialTheme.typography.labelSmall,
                        )
                    }
                },
                onClick = {},
                enabled = false,
            )
            HorizontalDivider()
            if (session.activeRole != "PASSENGER" && session.isPassenger) {
                DropdownMenuItem(
                    text = { Text("Mode Penumpang") },
                    leadingIcon = { Icon(Icons.Filled.Person, contentDescription = null) },
                    onClick = {
                        open = false
                        onSwitchRole("PASSENGER")
                    },
                )
            }
            if (session.activeRole != "DRIVER" && session.isDriver) {
                DropdownMenuItem(
                    text = { Text("Mode Driver") },
                    leadingIcon = { Icon(Icons.Filled.LocalTaxi, contentDescription = null) },
                    onClick = {
                        open = false
                        onSwitchRole("DRIVER")
                    },
                )
            }
            HorizontalDivider()
            DropdownMenuItem(
                text = { Text("Keluar") },
                leadingIcon = { Icon(Icons.AutoMirrored.Filled.Logout, contentDescription = null) },
                onClick = {
                    open = false
                    onLogout()
                },
            )
        }
    }
}

// Label peran berbahasa Indonesia.
fun roleLabel(role: String): String = when (role) {
    "PASSENGER" -> "Penumpang"
    "DRIVER" -> "Driver"
    "ADMIN" -> "Admin"
    else -> role
}
