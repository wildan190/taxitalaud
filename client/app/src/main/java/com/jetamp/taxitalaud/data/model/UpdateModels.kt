package com.jetamp.taxitalaud.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// Rilis GitHub dari endpoint `/repos/{owner}/{repo}/releases/latest`. Hanya
// kolom yang dipakai yang dipetakan; kolom lain diabaikan konverter Json.
@Serializable
data class GithubRelease(
    @SerialName("tag_name") val tagName: String = "",
    val name: String = "",
    val body: String = "",
    @SerialName("html_url") val htmlUrl: String = "",
    val assets: List<GithubAsset> = emptyList(),
)

@Serializable
data class GithubAsset(
    val name: String = "",
    @SerialName("browser_download_url") val downloadUrl: String = "",
)

// Pembaruan aplikasi yang siap ditawarkan ke pengguna. `apkUrl` kosong berarti
// APK per-ABI tidak ditemukan; UI memakai `releaseUrl` sebagai cadangan.
data class AppUpdate(
    val version: String,
    val notes: String,
    val releaseUrl: String,
    val apkUrl: String,
)
