// App Android di Vord Cockpit: schermi e pulsanti degli aerei di DCS, collegata all'agent sul PC.
plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

val ver = rootProject.file("VERSION").readText().trim().split(" ")

android {
    namespace = "lab711.vordcockpit"
    compileSdk = 35
    defaultConfig {
        applicationId = "lab711.vordcockpit"
        minSdk = 30 // Android 11 (scelta dell'utente)
        targetSdk = 35
        versionCode = ver[0].toInt()
        versionName = ver[1]
    }
    signingConfigs {
        create("release") {
            // chiave di firma fuori dal repository (~/android/chiavi): se si perde, gli aggiornamenti non si installano sopra
            storeFile = file(System.getenv("VORD_KEYSTORE") ?: "${System.getProperty("user.home")}/android/chiavi/vord-cockpit.jks")
            storePassword = System.getenv("VORD_KEYSTORE_PASSWORD")
            keyAlias = "vord-cockpit"
            keyPassword = System.getenv("VORD_KEYSTORE_PASSWORD")
        }
    }
    buildTypes {
        release {
            isMinifyEnabled = false
            signingConfig = signingConfigs.getByName("release")
        }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions { jvmTarget = "17" }
    testOptions { unitTests.isIncludeAndroidResources = true }
}

dependencies {
    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.activity:activity-ktx:1.9.3")
    implementation("com.journeyapps:zxing-android-embedded:4.3.0")
    testImplementation("junit:junit:4.13.2")
    testImplementation("org.json:json:20240303")
    testImplementation("org.robolectric:robolectric:4.14.1")
    testImplementation("androidx.test:core:1.6.1")
}
