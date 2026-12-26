#!/bin/sh
# Builds build/Preen-VERSION-x86_64.flatpak, a single-file download for GitHub releases (not for
# Flathub, which refuses system utilities). Run from the repo root. Needs flatpak, Go (or ENGINE=
# a static preen binary) and org.kde.Sdk//6.12 with org.kde.Platform//6.12 installed.
set -eu
ID=uk.yousufkhan.preen
KDE=6.12
V=${VERSION:-$(sed -n 's/^VERSION ?= //p' Makefile)}
APP=build/flatpak/app

rm -rf build/flatpak
mkdir -p build/flatpak
flatpak build-init "$APP" $ID org.kde.Sdk org.kde.Platform $KDE
flatpak build --filesystem="$PWD" "$APP" make -s B="$PWD/build/flatpak/obj" VERSION="$V" "$PWD/build/flatpak/obj/preen-gui"

# Static, because the host runs it directly, outside the runtime.
if [ -n "${ENGINE:-}" ]; then
	install -Dm755 "$ENGINE" "$APP/files/bin/preen"
else
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "-s -w -X main.version=$V" -o "$APP/files/bin/preen" .
fi
install -Dm755 build/flatpak/obj/preen-gui "$APP/files/bin/preen-gui"
install -Dm644 gui/preen.svg "$APP/files/share/icons/hicolor/scalable/apps/$ID.svg"
mkdir -p "$APP/files/share/applications"
sed -e "s/^Icon=.*/Icon=$ID/" -e "s/^StartupWMClass=.*/StartupWMClass=$ID/" packaging/preen.desktop >"$APP/files/share/applications/$ID.desktop"

# org.freedesktop.Flatpak lets the app run its engine on the host: full access, needed to clean it.
# filesystem=host makes the folder picker return real paths, which the host engine needs.
flatpak build-finish "$APP" --command=preen-gui --share=ipc --socket=wayland --socket=fallback-x11 --device=dri --filesystem=host --talk-name=org.freedesktop.Flatpak
flatpak build-export build/flatpak/repo "$APP" stable
flatpak build-bundle --runtime-repo=https://dl.flathub.org/repo/flathub.flatpakrepo \
	build/flatpak/repo "build/Preen-$V-x86_64.flatpak" $ID stable
