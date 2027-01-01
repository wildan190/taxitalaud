package com.jetamp.taxitalaud.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp

// Skema warna tema terang: oranye brand sebagai warna utama, latar abu terang,
// dan permukaan putih agar kartu tampak "mengambang" seperti Gojek/Grab.
private val LightColors = lightColorScheme(
    primary = Orange,
    onPrimary = Color.White,
    primaryContainer = OrangeSoft,
    onPrimaryContainer = OrangeOnSoft,

    secondary = Green,
    onSecondary = Color.White,
    secondaryContainer = GreenSoft,
    onSecondaryContainer = GreenOnSoft,

    tertiary = Amber,
    onTertiary = Color.White,

    background = Background,
    onBackground = Ink,
    surface = SurfaceWhite,
    onSurface = Ink,
    surfaceVariant = SurfaceMuted,
    onSurfaceVariant = InkMuted,

    // Kartu Material 3 (ElevatedCard/Card) memakai permukaan ini.
    surfaceContainerLowest = Color.White,
    surfaceContainerLow = SurfaceWhite,
    surfaceContainer = SurfaceMuted,
    surfaceContainerHigh = SurfaceMuted,
    surfaceContainerHighest = OutlineHair,

    outline = OutlineSoft,
    outlineVariant = OutlineHair,

    error = Red,
    onError = Color.White,
    errorContainer = RedSoft,
    onErrorContainer = RedOnSoft,
)

// Skema gelap: memakai oranye yang dicerahkan agar kontras tetap nyaman.
private val DarkColors = darkColorScheme(
    primary = OrangeDarkTheme,
    onPrimary = OrangeOnDark,
    primaryContainer = OrangeSoftDark,
    onPrimaryContainer = Color(0xFFFFD9CC),

    secondary = Green,
    onSecondary = Color.White,
    secondaryContainer = Color(0xFF113F2A),
    onSecondaryContainer = Color(0xFFB7E7CC),

    tertiary = Amber,
    onTertiary = Color(0xFF3A2A00),

    background = BackgroundDark,
    onBackground = InkOnDark,
    surface = SurfaceDark,
    onSurface = InkOnDark,
    surfaceVariant = SurfaceMutedDark,
    onSurfaceVariant = InkMutedOnDark,

    surfaceContainerLowest = Color(0xFF101116),
    surfaceContainerLow = SurfaceDark,
    surfaceContainer = SurfaceMutedDark,
    surfaceContainerHigh = SurfaceMutedDark,
    surfaceContainerHighest = OutlineDark,

    outline = OutlineDark,
    outlineVariant = Color(0xFF2C2D34),

    error = Color(0xFFF87171),
    onError = Color(0xFF3A0A0A),
    errorContainer = Color(0xFF4A1D1D),
    onErrorContainer = Color(0xFFFBD5D5),
)

// Sudut membulat lebih besar untuk nuansa kartu aplikasi ride-hailing.
private val TalaudShapes = Shapes(
    extraSmall = RoundedCornerShape(8.dp),
    small = RoundedCornerShape(12.dp),
    medium = RoundedCornerShape(16.dp),
    large = RoundedCornerShape(22.dp),
    extraLarge = RoundedCornerShape(28.dp),
)

@Composable
fun TaxiTalaudTheme(
    darkTheme: Boolean = isSystemInDarkTheme(),
    content: @Composable () -> Unit,
) {
    MaterialTheme(
        colorScheme = if (darkTheme) DarkColors else LightColors,
        shapes = TalaudShapes,
        typography = Typography,
        content = content,
    )
}
