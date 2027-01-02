package com.jetamp.taxitalaud.data.repo

import com.jetamp.taxitalaud.data.model.GithubAsset
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

// Logika perbandingan versi & pemilihan APK pembaruan dari GitHub Releases.
class UpdateCheckerTest {

    @Test
    fun `tag dengan awalan v dinormalkan`() {
        assertEquals("1.12.0", normalizedVersion("v1.12.0"))
        assertEquals("1.12.0", normalizedVersion("V1.12.0"))
        assertEquals("2.0.0", normalizedVersion("2.0.0"))
    }

    @Test
    fun `versi lebih baru terdeteksi`() {
        assertTrue(isNewerVersion("1.12.0", "v1.13.0"))
        assertTrue(isNewerVersion("1.12.0", "1.12.1"))
        assertTrue(isNewerVersion("1.9.0", "1.10.0"))
        assertFalse(isNewerVersion("1.12.0", "1.12.0"))
        assertFalse(isNewerVersion("1.13.0", "1.12.0"))
    }

    @Test
    fun `komponen versi yang hilang dianggap nol`() {
        assertFalse(isNewerVersion("1.12", "1.12.0"))
        assertTrue(isNewerVersion("1.11", "1.12.0"))
    }

    @Test
    fun `sufiks pra-rilis diabaikan`() {
        assertFalse(isNewerVersion("1.12.0", "1.12.0-rc1"))
    }

    @Test
    fun `apk dipilih sesuai abi perangkat`() {
        val assets = listOf(
            GithubAsset("app-arm64-v8a-release.apk", "https://example.com/arm64.apk"),
            GithubAsset("app-armeabi-v7a-release.apk", "https://example.com/armv7.apk"),
            GithubAsset("app-x86_64-release.apk", "https://example.com/x86.apk"),
        )
        assertEquals(
            "https://example.com/arm64.apk",
            selectApkUrl(assets, listOf("arm64-v8a")),
        )
        assertEquals(
            "https://example.com/x86.apk",
            selectApkUrl(assets, listOf("x86_64", "arm64-v8a")),
        )
    }

    @Test
    fun `perangkat arm64 memakai apk armeabi bila arm64 tidak tersedia`() {
        val assets = listOf(
            GithubAsset("app-armeabi-v7a-release.apk", "https://example.com/armv7.apk"),
            GithubAsset("app-x86_64-release.apk", "https://example.com/x86.apk"),
        )
        assertEquals(
            "https://example.com/armv7.apk",
            selectApkUrl(assets, listOf("arm64-v8a")),
        )
    }

    @Test
    fun `url kosong bila tidak ada apk`() {
        assertEquals("", selectApkUrl(emptyList(), listOf("arm64-v8a")))
    }

    @Test
    fun `hanya berkas apk yang dipertimbangkan`() {
        val assets = listOf(
            GithubAsset("catatan-rilis.txt", "https://example.com/notes.txt"),
            GithubAsset("app-arm64-v8a-release.apk", "https://example.com/arm64.apk"),
        )
        assertEquals(
            "https://example.com/arm64.apk",
            selectApkUrl(assets, listOf("arm64-v8a")),
        )
    }
}
