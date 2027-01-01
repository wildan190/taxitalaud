plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
}

android {
    namespace = "com.jetamp.taxitalaud"
    compileSdk {
        version = release(37)
    }

    defaultConfig {
        applicationId = "com.jetamp.taxitalaud"
        minSdk = 30
        targetSdk = 37
        versionCode = 1
        versionName = "1.0"

        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"

        // Basis URL API. Bawaan menunjuk ke host dari emulator Android
        // (10.0.2.2 = localhost host). Untuk perangkat fisik, lewati opsi Gradle:
        //   ./gradlew installDebug -PapiBaseUrl=http://127.0.0.1:8080/
        // dipakai bersama `adb reverse tcp:8080 tcp:8080`, atau isi alamat LAN host.
        val apiBaseUrl = (project.findProperty("apiBaseUrl") as String?) ?: "http://10.0.2.2:8080/"
        buildConfigField("String", "API_BASE_URL", "\"$apiBaseUrl\"")
    }

    buildTypes {
        release {
            optimization {
                enable = true
                // Sertakan kode aplikasi agar ikut di-shrink & obfuscate R8,
                // bukan hanya library. Aturan keep di src/main/keepRules.
                packageScope = setOf(
                    "com.jetamp.taxitalaud.**",
                    "androidx.**",
                    "kotlin.**",
                    "kotlinx.**",
                )
            }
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