package com.jetamp.taxitalaud

import android.app.Application
import com.jetamp.taxitalaud.di.AppContainer
import com.jetamp.taxitalaud.di.AppGraph

// Titik masuk proses aplikasi. Merakit dependensi sekali untuk seluruh proses.
class TaxiTalaudApp : Application() {
    override fun onCreate() {
        super.onCreate()
        AppGraph.container = AppContainer(this)
    }
}
