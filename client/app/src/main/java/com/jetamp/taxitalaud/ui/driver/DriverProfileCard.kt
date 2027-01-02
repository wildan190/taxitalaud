package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Badge
import androidx.compose.material.icons.filled.LocalTaxi
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.Driver
import com.jetamp.taxitalaud.ui.components.IconBadge
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.StatusPill
import com.jetamp.taxitalaud.ui.theme.Green
import com.jetamp.taxitalaud.ui.theme.GreenSoft
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.ui.theme.OrangeSoft
import com.jetamp.taxitalaud.util.Format

// Kartu profil driver: nama, status verifikasi, kendaraan, dan rating.
@Composable
internal fun DriverProfileCard(driver: Driver) {
    val approved = driver.status == "APPROVED"
    SectionCard(
        title = "Profil Driver",
        subtitle = "Identitas dan status verifikasi Anda",
        icon = Icons.Filled.Badge,
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconBadge(
                icon = Icons.Filled.LocalTaxi,
                tint = if (approved) Green else Orange,
                container = if (approved) GreenSoft else OrangeSoft,
                size = 48.dp,
            )
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Text(
                    text = driver.fullName.ifBlank { "Driver" },
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold,
                )
                Text(
                    text = Format.vehicleType(driver.vehicleType),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            StatusPill(
                text = Format.driverStatus(driver.status),
                container = if (approved) Green else MaterialTheme.colorScheme.error,
            )
        }

        Spacer(Modifier.height(14.dp))
        HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
        Spacer(Modifier.height(6.dp))
        KeyValueRow("Pelat", driver.vehiclePlate.ifBlank { "—" })
        KeyValueRow("SIM", driver.licenseNumber.ifBlank { "—" })
        KeyValueRow("Rating", "%.1f".format(driver.rating))
        KeyValueRow("Total trip", driver.totalTrips.toString())
    }
}
