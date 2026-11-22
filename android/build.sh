#!/usr/bin/env bash
# Costruisce l'APK firmato (SDK in ~/android, chiave in ~/android/chiavi: non perderla, non va nel repository).
# Per una versione nuova: aumenta i numeri in VERSION («codice nome»).
set -euo pipefail
cd "$(dirname "$0")"
export JAVA_HOME=$HOME/android/jdk ANDROID_HOME=$HOME/android/sdk
export VORD_KEYSTORE=$HOME/android/chiavi/vord-cockpit.jks VORD_KEYSTORE_PASSWORD="$(cat $HOME/android/chiavi/password)"
G=$HOME/android/gradle-8.10.2/bin/gradle
$G --no-daemon -q testReleaseUnitTest assembleRelease
mkdir -p dist
v=$(cut -d' ' -f2 VERSION)
cp app/build/outputs/apk/release/app-release.apk "dist/VordCockpit-$v.apk"
ls -la "dist/VordCockpit-$v.apk"
