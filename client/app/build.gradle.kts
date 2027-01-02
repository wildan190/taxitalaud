plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
    // Plugin Google Services: memproses google-services.json (Firebase) saat build.
    alias(libs.plugins.google.services)
}

// Kredensial keystore rilis dibaca dari variabel lingkungan (diisi GitHub
// Actions dari secrets). Bila salah satu kosong — mis. saat build lokal —
// APK rilis tetap dibangun tanpa tanda tangan supaya `assembleRelease` tidak
// gagal hanya karena keystore belum tersedia.
val releaseKeystoreFile = System.getenv("ANDROID_KEYSTORE_FILE")
val releaseKeystorePassword = System.getenv("ANDROID_KEYSTORE_PASSWORD")
val releaseKeyAlias = System.getenv("ANDROID_KEY_ALIAS")
val releaseKeyPassword = System.getenv("ANDROID_KEY_PASSWORD")
val hasReleaseSigning = listOf(
    releaseKeystoreFile,
    releaseKeystorePassword,
    releaseKeyAlias,
    releaseKeyPassword,
).all { !it.isNullOrBlank() }

// Versi aplikasi dapat ditimpa lewat opsi Gradle -PappVersionName / -PappVersionCode.
// .github/workflows/android-release.yml mengisinya dari nama tag rilis sehingga
// versionName APK selalu sama dengan tag (mis. tag `v1.14.1` -> "1.14.1" / 14001).
// Nilai baku di bawah hanya dipakai untuk build lokal / tanpa tag.
val appVersionName = (findProperty("appVersionName") as String?) ?: "1.14.1"
val appVersionCode = (findProperty("appVersionCode") as String?)?.toIntOrNull() ?: 14_001

android {
    namespace = "com.jetamp.taxitalaud"
    compileSdk {
        version = release(37)
    }

    defaultConfig {
        applicationId = "com.jetamp.taxitalaud"
        minSdk = 30
        targetSdk = 37
        versionCode = appVersionCode
        versionName = appVersionName

        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"

        // Client ID OAuth (tipe Web) dari google-services.json. Dipakai sebagai
        // serverClientId saat meminta ID token Google Sign-In; backend memvalidasi
        // klaim `aud` token terhadap client ID yang sama.
        buildConfigField(
            "String",
            "GOOGLE_WEB_CLIENT_ID",
            "\"913143241134-sl8ah3tt6a75i0ss36uqfu09ueovr074.apps.googleusercontent.com\"",
        )

        // Repo GitHub sumber rilis APK. Aplikasi tidak dipasarkan di Play Store
        // sehingga pembaruan diperiksa dari GitHub Releases repo ini (owner/name).
        buildConfigField("String", "GITHUB_REPO", "\"wildan190/taxitalaud\"")
    }

    // Tanda tangan rilis hanya dibuat bila keystore tersedia (lihat variabel di
    // atas). Di GitHub Actions keystore ditulis dari secret sebelum build.
    signingConfigs {
        if (hasReleaseSigning) {
            create("release") {
                storeFile = file(releaseKeystoreFile!!)
                storePassword = releaseKeystorePassword
                keyAlias = releaseKeyAlias
                keyPassword = releaseKeyPassword
            }
        }
    }

    // APK dipecah per ABI supaya ukuran unduhan lebih kecil (satu APK per
    // arsitektur, tanpa APK universal). Rilis per ABI dihasilkan oleh
    // .github/workflows/android-release.yml.
    splits {
        abi {
            isEnable = true
            reset()
            include("arm64-v8a", "armeabi-v7a", "x86_64")
            isUniversalApk = false
        }
    }

    buildTypes {
        // Basis URL API diisi per tipe build dan bisa ditimpa lewat opsi Gradle:
        //   ./gradlew installDebug -PapiBaseUrl=http://192.168.1.10:8080/
        debug {
            // Bawaan menunjuk ke host dari emulator Android (10.0.2.2 = localhost
            // host). Untuk perangkat fisik, lewati opsi Gradle:
            //   ./gradlew installDebug -PapiBaseUrl=http://127.0.0.1:8080/
            // dipakai bersama `adb reverse tcp:8080 tcp:8080`, atau isi alamat LAN host.
            val apiBaseUrl = (project.findProperty("apiBaseUrl") as String?) ?: "http://10.0.2.2:8080/"
            buildConfigField("String", "API_BASE_URL", "\"$apiBaseUrl\"")
        }
        release {
            // Produksi: API yang di-deploy via Coolify (HTTPS).
            val apiBaseUrl =
                (project.findProperty("apiBaseUrl") as String?) ?: "https://api-taxitalaud.phoenixtech.web.id/"
            buildConfigField("String", "API_BASE_URL", "\"$apiBaseUrl\"")
            if (hasReleaseSigning) {
                signingConfig = signingConfigs.getByName("release")
            }
            // Shrink + obfuscate memakai jalur R8 klasik yang stabil.
            // Aturan keep tambahan tetap dipungut otomatis oleh AGP dari
            // src/main/keepRules/ (lihat rules.keep).
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"))
        }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }
    buildFeatures {
        compose = true
        buildConfig = true
    }
}

dependencies {
    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.compose.material3)
    implementation(libs.androidx.compose.material.icons)
    implementation(libs.androidx.compose.ui)
    implementation(libs.androidx.compose.ui.graphics)
    implementation(libs.androidx.compose.ui.tooling.preview)
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.lifecycle.runtime.ktx)
    implementation(libs.androidx.lifecycle.runtime.compose)
    implementation(libs.androidx.lifecycle.viewmodel.compose)

    implementation(libs.kotlinx.serialization.json)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.retrofit)
    implementation(libs.retrofit.kotlinx.serialization)
    implementation(libs.okhttp)
    implementation(libs.okhttp.logging)
    // Peta OpenStreetMap (gratis, tanpa API key).
    implementation(libs.osmdroid.android)
    // Penyimpanan token terenkripsi (EncryptedSharedPreferences).
    implementation(libs.androidx.security.crypto)
    // Chrome Custom Tab untuk membuka halaman pembayaran Midtrans.
    implementation(libs.androidx.browser)
    // Firebase Cloud Messaging (notifikasi push). Versi dikelola Firebase BoM.
    implementation(platform(libs.firebase.bom))
    implementation(libs.firebase.messaging)
    // Firebase Authentication: menukar ID token Google dengan sesi Firebase.
    implementation(libs.firebase.auth)
    // Google Sign-In penumpang (Credential Manager + Google ID token).
    implementation(libs.androidx.credentials)
    implementation(libs.androidx.credentials.play.services.auth)
    implementation(libs.googleid)

    testImplementation(libs.junit)
    testImplementation(libs.kotlinx.coroutines.test)
    testImplementation(libs.mockk)
    testImplementation(libs.turbine)

    androidTestImplementation(platform(libs.androidx.compose.bom))
    androidTestImplementation(libs.androidx.compose.ui.test.junit4)
    androidTestImplementation(libs.androidx.espresso.core)
    androidTestImplementation(libs.androidx.junit)
    debugImplementation(libs.androidx.compose.ui.test.manifest)
    debugImplementation(libs.androidx.compose.ui.tooling)
}