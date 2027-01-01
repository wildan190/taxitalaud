package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.Driver
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.StatusPill
import com.jetamp.taxitalaud.util.Format

// Kartu profil driver: nama, status verifikasi, kendaraan, dan rating.
@Composable
internal fun DriverProfileCard(driver: Driver) {
    SectionCard(title = "Profil Driver") {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(
                text = driver.fullName.ifBlank { "Driver" },
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.SemiBold,
            )
            StatusPill(
                text = Format.driverStatus(driver.status),
                container = if (driver.status == "APPROVED") {
                    MaterialTheme.colorScheme.primary
                } else {
                    MaterialTheme.colorScheme.error
                },
            )
        }
        Spacer(Modifier.height(8.dp))
        KeyValueRow("Kendaraan", Format.vehicleType(driver.vehicleType))
        KeyValueRow("Pelat", driver.vehiclePlate.ifBlank { "—" })
        KeyValueRow("Sim", driver.licenseNumber.ifBlank { "—" })
        KeyValueRow("Rating", "%.1f".format(driver.rating))
        KeyValueRow("Total trip", driver.totalTrips.toString())
    }
}
