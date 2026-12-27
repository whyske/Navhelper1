#!/usr/bin/env bash
# Сборка APK NavHelper.
#
# ═══════════════════════════════════════════════════════════════════════════
#  ПОЧЕМУ ДВА ЭТАПА
# ═══════════════════════════════════════════════════════════════════════════
# 1) `fyne package` собирает Go-часть (classes.dex + libgo_______.so) и
#    минимальный resources.arsc с ОДНОЙ иконкой в xxxhdpi и БЕЗ строковых
#    ресурсов. На части лаунчеров такая таблица ресурсов не читается — значок
#    и название показывались как «org.golang.app.GoNativeActivity» с роботом.
# 2) Поэтому manifest и ресурсы собираются отдельно через aapt2: адаптивная
#    иконка (mipmap-anydpi-v26), все плотности, @string/app_name,
#    roundIcon, иконка для уведомлений. Затем dex и .so из шага 1
#    подкладываются в aapt2-собранный APK.
#
# Подпись: ключ /home/user/keystore/navhelper.jks (тот же, что у 4.0–4.3).
# ═══════════════════════════════════════════════════════════════════════════
set -euo pipefail
cd "$(dirname "$0")"

VER=${1:-4.4.0}
BUILD=${2:-45}
BT=/home/user/sdk/build-tools/34.0.0
AJAR=/home/user/sdk/platforms/android-34/android.jar

export PATH=/usr/local/go/bin:$HOME/go/bin:$PATH
export JAVA_HOME=/usr/lib/jvm/java-21-openjdk-amd64
export PATH=$JAVA_HOME/bin:$PATH
export ANDROID_HOME=/home/user/sdk ANDROID_SDK_ROOT=/home/user/sdk
export ANDROID_NDK_HOME=/home/user/sdk/android-ndk-r27c
NDKBIN=/home/user/sdk/android-ndk-r27c/toolchains/llvm/prebuilt/linux-x86_64/bin
export CC=$NDKBIN/aarch64-linux-android24-clang
export CXX=$NDKBIN/aarch64-linux-android24-clang++
export TMPDIR=/home/user/tmpbuild; mkdir -p "$TMPDIR"

# 1. Go-часть
rm -f NavHelper.apk go_______.apk
fyne package --target android/arm64 --app-id ru.navhelper.app --icon Icon.png \
  --name NavHelper --app-version "$VER" --app-build "$BUILD"

# 2. Ресурсы + манифест через aapt2
"$BT/aapt2" compile --dir res -o "$TMPDIR/res.zip"
"$BT/aapt2" link -o "$TMPDIR/base.apk" -I "$AJAR" --manifest manifest_aapt2.xml \
  -R "$TMPDIR/res.zip" --auto-add-overlay --min-sdk-version 21 --target-sdk-version 29 \
  --version-code "$BUILD" --version-name "$VER"

# 3. Склейка
rm -rf "$TMPDIR/comb" && mkdir -p "$TMPDIR/comb/b"
(cd "$TMPDIR/comb/b" && unzip -q "$TMPDIR/base.apk" -d . \
  && unzip -q -o "$OLDPWD/NavHelper.apk" classes.dex "lib/arm64-v8a/libgo_______.so" \
  && zip -q -r -X ../out.apk .)

# 4. Подпись
KSPASS=$(cat /home/user/keystore/navhelper.keystore.pass)
"$BT/zipalign" -f -p 4 "$TMPDIR/comb/out.apk" "$TMPDIR/comb/aligned.apk"
"$BT/apksigner" sign --ks /home/user/keystore/navhelper.jks --ks-key-alias navhelper \
  --ks-pass "pass:$KSPASS" --key-pass "pass:$KSPASS" \
  --out "navhelper-v$VER.apk" "$TMPDIR/comb/aligned.apk"
echo "готово: navhelper-v$VER.apk"
