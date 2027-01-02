package com.jetamp.taxitalaud.data.repo

import android.os.Build
import com.jetamp.taxitalaud.BuildConfig
import com.jetamp.taxitalaud.data.model.AppUpdate
import com.jetamp.taxitalaud.data.model.GithubAsset
import com.jetamp.taxitalaud.data.model.GithubRelease
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient
import okhttp3.Request

// Memeriksa versi terbaru aplikasi lewat GitHub Releases (aplikasi tidak
// dipasarkan di Play Store, rilis dibagikan sebagai APK di repo GitHub).
// Mengembalikan null bila tidak ada versi lebih baru atau pemeriksaan gagal —
// kegagalan memeriksa tidak boleh mengganggu penggunaan aplikasi.
class UpdateChecker(
    private val repo: String,
    private val client: OkHttpClient,
    private val json: Json,
    private val currentVersion: String = BuildConfig.VERSION_NAME,
    private val abis: List<String> = Build.SUPPORTED_ABIS.toList(),
) {

    suspend fun latest(): AppUpdate? = withContext(Dispatchers.IO) {
        val release = fetchLatest() ?: return@withContext null
        if (!isNewerVersion(currentVersion, release.tagName)) return@withContext null
        AppUpdate(
            version = normalizedVersion(release.tagName),
            notes = release.body.trim(),
            releaseUrl = release.htmlUrl,
            apkUrl = selectApkUrl(release.assets, abis),
        )
    }

    private fun fetchLatest(): GithubRelease? {
        val request = Request.Builder()
            .url("https://api.github.com/repos/$repo/releases/latest")
            .header("Accept", "application/vnd.github+json")
            .header("X-GitHub-Api-Version", "2022-11-28")
            .build()
        val response = runCatching { client.newCall(request).execute() }.getOrNull() ?: return null
        response.use { res ->
            if (!res.isSuccessful) return null
            val body = res.body?.string().orEmpty()
            return runCatching {
                json.decodeFromString(GithubRelease.serializer(), body)
            }.getOrNull()
        }
    }
}

// Membuang awalan "v" (mis. "v1.12.0" -> "1.12.0").
internal fun normalizedVersion(tag: String): String =
    tag.trim().removePrefix("v").removePrefix("V")

// Membandingkan versi bergaya "x.y.z" secara numerik; komponen yang hilang
// dianggap nol (mis. "1.12" == "1.12.0").
internal fun isNewerVersion(current: String, latest: String): Boolean {
    val a = versionParts(current)
    val b = versionParts(latest)
    for (i in 0 until maxOf(a.size, b.size)) {
        val x = a.getOrElse(i) { 0 }
        val y = b.getOrElse(i) { 0 }
        if (y != x) return y > x
    }
    return false
}

private fun versionParts(version: String): List<Int> =
    normalizedVersion(version)
        // Abaikan sufiks pra-rilis (mis. "1.2.0-rc1" -> "1.2.0").
        .substringBefore('-')
        .split('.')
        .map { it.toIntOrNull() ?: 0 }

// Memilih APK rilis yang cocok dengan ABI perangkat. Bila tidak ada yang cocok
// persis, coba APK armeabi-v7a (dapat dijalankan perangkat arm64) lalu APK
// pertama yang tersedia.
internal fun selectApkUrl(assets: List<GithubAsset>, abis: List<String>): String {
    val apks = assets.filter {
        it.name.endsWith(".apk", ignoreCase = true) && it.downloadUrl.isNotBlank()
    }
    for (abi in abis) {
        apks.firstOrNull { it.name.contains(abi, ignoreCase = true) }
            ?.let { return it.downloadUrl }
    }
    if ("arm64-v8a" in abis) {
        apks.firstOrNull { it.name.contains("armeabi", ignoreCase = true) }
            ?.let { return it.downloadUrl }
    }
    return apks.firstOrNull()?.downloadUrl.orEmpty()
}
