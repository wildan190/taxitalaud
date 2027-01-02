package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AccountBalanceWallet
import androidx.compose.material.icons.filled.History
import androidx.compose.material.icons.filled.Stars
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.PointEntry
import com.jetamp.taxitalaud.data.model.TopUp
import com.jetamp.taxitalaud.ui.components.IconBadge
import com.jetamp.taxitalaud.ui.components.MessageBanner
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.theme.Green
import com.jetamp.taxitalaud.ui.theme.GreenSoft
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.ui.theme.OrangeSoft
import com.jetamp.taxitalaud.util.Format

// Nominal top-up cepat yang ditawarkan (Rupiah).
private val TopUpPresets = listOf(20_000L, 50_000L, 100_000L, 200_000L)

// Dialog isi saldo OrangePay: pilih metode pembayaran (QRIS/Mandiri/BRI/
// Permata/CIMB/BNI/DANA) dan nominal, lalu lanjut membuat transaksi Midtrans.
@Composable
internal fun TopUpDialog(
    balance: Long?,
    submitting: Boolean,
    error: String?,
    onDismiss: () -> Unit,
    onDismissError: () -> Unit,
    onSubmit: (Long, String) -> Unit,
) {
    // Nominal bebas yang sedang diketik penumpang (hanya angka).
    var amountText by remember { mutableStateOf("") }
    // Kanal pembayaran terpilih; bawaannya QRIS (kanal paling umum).
    var channel by remember { mutableStateOf(PaymentChannelOptions.first().code) }
    val amount = amountText.toLongOrNull() ?: 0L
    val valid = amount > 0

    AlertDialog(
        onDismissRequest = { if (!submitting) onDismiss() },
        shape = MaterialTheme.shapes.large,
        title = { Text("Isi Saldo OrangePay", fontWeight = FontWeight.Bold) },
        text = {
            Column(
                modifier = Modifier
                    .heightIn(max = 460.dp)
                    .verticalScroll(rememberScrollState()),
            ) {
                Text(
                    text = "Saldo saat ini: ${Format.rupiah(balance ?: 0L)}",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(14.dp))
                Text(
                    text = "Pilih nominal",
                    style = MaterialTheme.typography.labelLarge,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(8.dp))
                TopUpPresets.chunked(2).forEach { row ->
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        row.forEach { preset ->
                            TopUpPresetChip(
                                label = Format.rupiah(preset),
                                selected = amount == preset,
                                enabled = !submitting,
                                onClick = { amountText = preset.toString() },
                                modifier = Modifier
                                    .weight(1f)
                                    .testTag("chip_topup_$preset"),
                            )
                        }
                    }
                    Spacer(Modifier.height(8.dp))
                }
                OutlinedTextField(
                    value = amountText,
                    onValueChange = { input -> amountText = input.filter { it.isDigit() } },
                    label = { Text("Atau masukkan nominal (Rp)") },
                    placeholder = { Text("mis. 75000") },
                    singleLine = true,
                    enabled = !submitting,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                    shape = MaterialTheme.shapes.medium,
                    modifier = Modifier
                        .fillMaxWidth()
                        .testTag("field_topup_amount"),
                )
                Spacer(Modifier.height(14.dp))
                Text(
                    text = "Mau top-up via apa?",
                    style = MaterialTheme.typography.labelLarge,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(8.dp))
                PaymentChannelOptions.chunked(2).forEach { row ->
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        row.forEach { option ->
                            TopUpPresetChip(
                                label = option.label,
                                selected = channel == option.code,
                                enabled = !submitting,
                                onClick = { channel = option.code },
                                modifier = Modifier
                                    .weight(1f)
                                    .testTag("chip_channel_${option.code}"),
                            )
                        }
                        // Isi ruang kosong bila jumlah kanal ganjil pada baris ini.
                        if (row.size == 1) Spacer(Modifier.weight(1f))
                    }
                    Spacer(Modifier.height(8.dp))
                }
                if (error != null) {
                    Spacer(Modifier.height(4.dp))
                    MessageBanner(
                        message = error,
                        isError = true,
                        onDismiss = onDismissError,
                        modifier = Modifier.testTag("banner_topup_error"),
                    )
                }
            }
        },
        confirmButton = {
            TextButton(
                onClick = { onSubmit(amount, channel) },
                enabled = valid && !submitting,
                modifier = Modifier.testTag("btn_submit_topup"),
            ) {
                Text(if (submitting) "Memproses…" else "Isi Saldo")
            }
        },
        dismissButton = {
            TextButton(
                onClick = onDismiss,
                enabled = !submitting,
                modifier = Modifier.testTag("btn_cancel_topup"),
            ) {
                Text("Batal")
            }
        },
    )
}

// Kotak pilihan nominal top-up cepat yang dapat ditekan.
@Composable
private fun TopUpPresetChip(
    label: String,
    selected: Boolean,
    enabled: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Surface(
        shape = MaterialTheme.shapes.medium,
        color = if (selected) OrangeSoft else MaterialTheme.colorScheme.surface,
        border = BorderStroke(
            width = if (selected) 1.5.dp else 1.dp,
            color = if (selected) Orange else MaterialTheme.colorScheme.outline,
        ),
        modifier = modifier.clickable(enabled = enabled, onClick = onClick),
    ) {
        Text(
            text = label,
            modifier = Modifier
                .fillMaxWidth()
                .padding(vertical = 12.dp),
            style = MaterialTheme.typography.bodyLarge,
            fontWeight = FontWeight.SemiBold,
            color = if (selected) Orange else MaterialTheme.colorScheme.onSurface,
            textAlign = TextAlign.Center,
        )
    }
}

// Kartu riwayat top-up saldo OrangePay penumpang.
@Composable
internal fun TopUpHistoryCard(topUps: List<TopUp>) {
    SectionCard(
        title = "Riwayat Isi Saldo",
        subtitle = "Beberapa top-up terakhir Anda",
        icon = Icons.Filled.History,
    ) {
        if (topUps.isEmpty()) {
            Text(
                text = "Belum ada top-up.",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.padding(vertical = 4.dp),
            )
            return@SectionCard
        }
        topUps.take(10).forEachIndexed { index, topUp ->
            if (index > 0) {
                HorizontalDivider(
                    modifier = Modifier.padding(start = 54.dp),
                    color = MaterialTheme.colorScheme.outlineVariant,
                )
            }
            TopUpRow(topUp)
        }
    }
}

// Satu baris riwayat top-up: nominal, metode, dan status pembayarannya.
@Composable
private fun TopUpRow(topUp: TopUp) {
    val paid = topUp.status.uppercase() == "PAID"
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        IconBadge(
            icon = Icons.Filled.AccountBalanceWallet,
            tint = if (paid) Green else Orange,
            container = if (paid) GreenSoft else OrangeSoft,
            size = 42.dp,
        )
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                text = "Isi Saldo",
                style = MaterialTheme.typography.bodyMedium,
                fontWeight = FontWeight.Medium,
            )
            topUp.createdAt?.let { at ->
                Spacer(Modifier.height(2.dp))
                Text(
                    text = at,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
        Spacer(Modifier.width(8.dp))
        Column(horizontalAlignment = Alignment.End) {
            Text(
                text = Format.rupiah(topUp.grossAmountIdr),
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.Bold,
                color = MaterialTheme.colorScheme.onSurface,
            )
            Text(
                text = Format.topUpStatus(topUp.status),
                style = MaterialTheme.typography.labelSmall,
                color = if (paid) Green else MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

// Kartu riwayat mutasi poin bonus: bonus perjalanan, pemakaian, dan pengembalian.
@Composable
internal fun PointsHistoryCard(entries: List<PointEntry>) {
    SectionCard(
        title = "Riwayat Poin Bonus",
        subtitle = "10 poin per kelipatan Rp10.000 tiap transaksi",
        icon = Icons.Filled.Stars,
    ) {
        if (entries.isEmpty()) {
            Text(
                text = "Belum ada mutasi poin. Selesaikan perjalanan untuk mengumpulkan poin.",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.padding(vertical = 4.dp),
            )
            return@SectionCard
        }
        entries.take(10).forEachIndexed { index, entry ->
            if (index > 0) {
                HorizontalDivider(
                    modifier = Modifier.padding(start = 54.dp),
                    color = MaterialTheme.colorScheme.outlineVariant,
                )
            }
            PointRow(entry)
        }
    }
}

// Satu baris mutasi poin: keterangan, waktu, dan perubahan saldo poin.
@Composable
private fun PointRow(entry: PointEntry) {
    val gain = entry.delta >= 0
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        IconBadge(
            icon = Icons.Filled.Stars,
            tint = if (gain) Green else Orange,
            container = if (gain) GreenSoft else OrangeSoft,
            size = 42.dp,
        )
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                text = pointReasonLabel(entry.reason),
                style = MaterialTheme.typography.bodyMedium,
                fontWeight = FontWeight.Medium,
            )
            entry.createdAt?.let { at ->
                Spacer(Modifier.height(2.dp))
                Text(
                    text = at,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
        Spacer(Modifier.width(8.dp))
        Column(horizontalAlignment = Alignment.End) {
            Text(
                text = (if (gain) "+" else "-") + kotlin.math.abs(entry.delta),
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.Bold,
                color = if (gain) Green else Orange,
            )
            Text(
                text = "Saldo ${entry.balance}",
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

// Nama tampilan alasan mutasi poin.
private fun pointReasonLabel(reason: String): String = when (reason.uppercase()) {
    "BONUS_TRIP" -> "Bonus perjalanan"
    "REDEEM" -> "Pemakaian poin"
    "PENGEMBALIAN" -> "Pengembalian poin"
    else -> reason.ifBlank { "Mutasi poin" }
}

// Peringatan bahwa saldo dompet tidak mencukupi tarif yang dipilih.
@Composable
internal fun WalletInsufficientNotice(
    fare: Long,
    balance: Long,
    modifier: Modifier = Modifier,
) {
    Surface(
        color = MaterialTheme.colorScheme.errorContainer,
        shape = MaterialTheme.shapes.medium,
        modifier = modifier
            .fillMaxWidth()
            .testTag("notice_wallet_insufficient"),
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 14.dp, vertical = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(
                imageVector = Icons.Filled.AccountBalanceWallet,
                contentDescription = null,
                tint = MaterialTheme.colorScheme.onErrorContainer,
                modifier = Modifier.size(20.dp),
            )
            Spacer(Modifier.width(10.dp))
            Text(
                text = "Saldo dompet (${Format.rupiah(balance)}) tidak cukup untuk tarif " +
                    "${Format.rupiah(fare)}. Isi saldo dulu atau pilih metode lain.",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onErrorContainer,
            )
        }
    }
}
