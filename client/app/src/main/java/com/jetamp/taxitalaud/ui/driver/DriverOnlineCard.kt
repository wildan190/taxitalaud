package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.MyLocation
import androidx.compose.material.icons.filled.PowerSettingsNew
import androidx.compose.material3.Button
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.ui.components.IconBadge
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.theme.Green
import com.jetamp.taxitalaud.ui.theme.GreenSoft
import com.jetamp.taxitalaud.ui.theme.OrangeSoft

// Kartu status kerja driver: sakelar online/offline dan tombol kirim lokasi.
@Composable
internal fun DriverOnlineCard(
    online: Boolean,
    approved: Boolean,
    onToggle: () -> Unit,
    onSendLocation: () -> Unit,
) {
    SectionCard(title = "Status Kerja") {
        Surface(
            color = if (online) GreenSoft else MaterialTheme.colorScheme.surfaceVariant,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier.fillMaxWidth(),
        ) {
            Row(
                modifier = Modifier.padding(14.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                IconBadge(
                    icon = Icons.Filled.PowerSettingsNew,
                    tint = if (online) Green else MaterialTheme.colorScheme.onSurfaceVariant,
                    container = if (online) Green.copy(alpha = 0.16f) else OrangeSoft,
                    size = 44.dp,
                )
                Spacer(Modifier.width(12.dp))
                Column(Modifier.weight(1f)) {
                    Text(
                        text = if (online) "Online" else "Offline",
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.Bold,
                        color = if (online) Green else MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Text(
                        text = if (online) "Menerima order di sekitar Anda." else "Anda tidak menerima order.",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
                Switch(
                    checked = online,
                    onCheckedChange = { onToggle() },
                    enabled = approved,
                    modifier = Modifier.testTag("switch_online"),
                )
            }
        }

        if (!approved) {
            Spacer(Modifier.height(10.dp))
            Text(
                text = "Akun driver belum diverifikasi admin. Hubungi admin untuk aktivasi.",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.error,
            )
        }

        Spacer(Modifier.height(12.dp))
        Button(
            onClick = onSendLocation,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier
                .fillMaxWidth()
                .height(52.dp)
                .testTag("btn_send_location"),
        ) {
            Icon(Icons.Filled.MyLocation, contentDescription = null)
            Spacer(Modifier.width(8.dp))
            Text("Kirim lokasi sekarang", fontWeight = FontWeight.SemiBold)
        }
    }
}
