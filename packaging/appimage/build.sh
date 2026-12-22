#!/bin/sh
# Builds Preen.AppImage for distributions whose own Qt or Kirigami is too old for the
# .deb (Ubuntu 24.04 LTS and similar). Run as root in a clean ubuntu:24.04 container
# from the repository root; Go must be on PATH. The AppImage runs on glibc 2.39 or newer.
#
#   docker run --rm -v "$PWD":/src -w /src ubuntu:24.04 sh packaging/appimage/build.sh
set -eu

QT_VERSION=6.8.3
KF_VERSION=6.13.0
VERSION=${VERSION:-$(sed -n 's/^var version = "\(.*\)"/\1/p' main.go)}
WORK=${WORK:-/opt/preen-appimage}
QT=$WORK/qt/$QT_VERSION/gcc_64
OUT=${OUT:-build}

if [ ! -x "$QT/bin/qmake" ]; then
    apt-get update -qq
    DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends \
        build-essential cmake ninja-build python3-venv git curl ca-certificates file patchelf pkg-config xz-utils \
        libgl-dev libegl-dev libxkbcommon-dev libxkbcommon-x11-0 libfontconfig1-dev libfreetype-dev libwayland-dev \
        libx11-xcb1 libxcb-cursor0 libxcb-icccm4 libxcb-keysyms1 libxcb-shape0 libxcb-render-util0 libxcb-image0 \
        libxcb-randr0 libxcb-xinerama0 libxcb-xkb1 libdbus-1-3 libglib2.0-0 desktop-file-utils gettext
    python3 -m venv "$WORK/aqt"
    "$WORK/aqt/bin/pip" -q install aqtinstall
    # Qt from qt.io: Ubuntu 24.04 ships Qt 6.4 and no KDE Frameworks 6
    "$WORK/aqt/bin/aqt" install-qt linux desktop "$QT_VERSION" linux_gcc_64 -m qtshadertools -O "$WORK/qt"
fi

if [ ! -e "$QT/lib/libKirigami.so.6" ]; then
    mkdir -p "$WORK/src"
    # KDE's release server; invent.kde.org refuses GitHub's build machines
    while read -r sum r; do
        [ -d "$WORK/src/$r" ] && continue
        t=$r-$KF_VERSION.tar.xz
        curl -fsSL --retry 5 --retry-all-errors -o "$WORK/src/$t" "https://download.kde.org/stable/frameworks/${KF_VERSION%.*}/$t"
        echo "$sum  $WORK/src/$t" | sha256sum -c -
        tar xJf "$WORK/src/$t" -C "$WORK/src"
        mv "$WORK/src/$r-$KF_VERSION" "$WORK/src/$r"
    done <<SUMS
7006017c00c817ff4c056995146d271791d1487a398d39ea6cac1cd59a8bf402 extra-cmake-modules
dd5aa1b5b8fbc4eb731227851af7ca9caa1dcaac0dc99421dbd3d0d58d988329 kirigami
SUMS
    cmake -S "$WORK/src/extra-cmake-modules" -B "$WORK/b-ecm" -G Ninja -DCMAKE_INSTALL_PREFIX="$QT" -DBUILD_TESTING=OFF \
        -DBUILD_HTML_DOCS=OFF -DBUILD_MAN_DOCS=OFF -DBUILD_QTHELP_DOCS=OFF
    cmake --build "$WORK/b-ecm" && cmake --install "$WORK/b-ecm"
    cmake -S "$WORK/src/kirigami" -B "$WORK/b-kirigami" -G Ninja -DCMAKE_PREFIX_PATH="$QT" -DCMAKE_INSTALL_PREFIX="$QT" \
        -DCMAKE_BUILD_TYPE=Release -DBUILD_TESTING=OFF -DBUILD_EXAMPLES=OFF -DUSE_DBUS=OFF \
        -DKDE_INSTALL_QMLDIR=qml -DKDE_INSTALL_PLUGINDIR=plugins -DKDE_INSTALL_LIBDIR=lib
    cmake --build "$WORK/b-kirigami" && cmake --install "$WORK/b-kirigami"
fi

# Preen itself, linked against the Qt above
PKG_CONFIG_PATH="$QT/lib/pkgconfig" make B="$OUT/appimage-bin" VERSION="$VERSION" MOC="$QT/libexec/moc" RCC="$QT/libexec/rcc"

# AppDir: the engine next to preen-gui (which finds it there), Qt, Kirigami and the QML it imports
APPDIR="$OUT/AppDir"
rm -rf "$APPDIR"
install -Dm755 "$OUT/appimage-bin/preen" "$APPDIR/usr/bin/preen"
mkdir -p "$APPDIR/apprun-hooks"
# The KDE desktop style is not bundled; Fusion follows the system's light or dark setting.
printf 'export QT_QUICK_CONTROLS_STYLE="${QT_QUICK_CONTROLS_STYLE:-Fusion}"\n' > "$APPDIR/apprun-hooks/preen-style.sh"

TOOLS="$WORK/tools"
mkdir -p "$TOOLS"
fetch() { [ -s "$TOOLS/$1" ] || curl -fsSL --retry 5 --retry-all-errors -o "$TOOLS/$1" "$2"; chmod +x "$TOOLS/$1"; }
fetch linuxdeploy-x86_64.AppImage https://github.com/linuxdeploy/linuxdeploy/releases/download/continuous/linuxdeploy-x86_64.AppImage
fetch linuxdeploy-plugin-qt-x86_64.AppImage https://github.com/linuxdeploy/linuxdeploy-plugin-qt/releases/download/continuous/linuxdeploy-plugin-qt-x86_64.AppImage
# static type2 runtime: the AppImage needs fusermount3, not the old libfuse2
fetch runtime-x86_64 https://github.com/AppImage/type2-runtime/releases/download/continuous/runtime-x86_64
export LDAI_RUNTIME_FILE="$TOOLS/runtime-x86_64"
export PATH="$TOOLS:$QT/bin:$PATH" APPIMAGE_EXTRACT_AND_RUN=1 QMAKE="$QT/bin/qmake"
export QML_SOURCES_PATHS="$PWD/gui/qml" LD_LIBRARY_PATH="$QT/lib"
export EXTRA_QT_MODULES="svg" EXTRA_PLATFORM_PLUGINS="libqwayland-egl.so;libqwayland-generic.so;libqoffscreen.so" # offscreen: headless smoke tests and PREEN_SCREENSHOT
export LDAI_OUTPUT="$OUT/Preen-$VERSION-x86_64.AppImage" LINUXDEPLOY_OUTPUT_VERSION="$VERSION"
linuxdeploy-x86_64.AppImage --appdir "$APPDIR" -e "$OUT/appimage-bin/preen-gui" \
    -d packaging/preen.desktop -i gui/preen.svg --plugin qt --output appimage
echo "Built $LDAI_OUTPUT"
