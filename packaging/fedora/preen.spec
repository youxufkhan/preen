Name:           preen
Version:        0.1.7
Release:        1%{?dist}
Summary:        Clean, uninstall, analyze and monitor Linux
License:        GPL-3.0-or-later
URL:            https://github.com/youxufkhan/preen
Source0:        %{url}/archive/refs/tags/v%{version}.tar.gz#/%{name}-%{version}.tar.gz

BuildRequires:  golang >= 1.26
BuildRequires:  gcc-c++
BuildRequires:  make
BuildRequires:  pkgconf-pkg-config
BuildRequires:  qt6-qtbase-devel
BuildRequires:  qt6-qtdeclarative-devel
Requires:       kf6-kirigami
Requires:       qt6-qtsvg
Requires:       polkit
Requires:       glib2
Recommends:     kf6-qqc2-desktop-style

# Go binary is built statically without debug info.
%global debug_package %{nil}

%description
Preen removes caches, logs, old kernels and developer caches; uninstalls
packages, Flatpak and AppImage apps with their leftovers; shows what uses
disk space; and reports live system health. Every change is shown for
review first.

%prep
%autosetup

%build
export CGO_ENABLED=0
%make_build VERSION=%{version}

%check
go test ./...

%install
%make_install VERSION=%{version} PREFIX=%{_prefix}

%files
%license LICENSE
%doc README.md
%{_bindir}/preen
%{_bindir}/preen-gui
%{_datadir}/applications/preen.desktop
%{_datadir}/icons/hicolor/scalable/apps/preen.svg
%{_datadir}/polkit-1/actions/org.preen.helper.policy
