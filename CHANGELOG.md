# Changelog

## [0.1.7](https://github.com/youxufkhan/preen/releases/tag/v0.1.7) (2026-12-26)

- New: a single-file Flatpak on the releases page (x86_64). It is not on Flathub. It needs full access to your system to clean it, so the Flatpak sandbox does not protect you, and it does not update itself. Admin actions work only with a system-wide install (`flatpak install --system`). Tested on Fedora 45 KDE only; removing system packages is untested on atomic desktops such as Kinoite and Bazzite.

## [0.1.6](https://github.com/youxufkhan/preen/releases/tag/v0.1.6) (2026-12-22)

- **Fixed: in the desktop app, clicking a checkbox in Clean, Projects, Installers, Maintenance or an uninstall review changed how it looked but not what was selected.** An item you unticked that way was still removed if you confirmed. The review list before removal showed the real selection, and clicking the row's text worked. Affects 0.1.3 to 0.1.5; please update.
- Failed and skipped items show their icon instead of a plain coloured square, and a cancelled clean says "Nothing removed".
- Maintenance no longer mentions snap on systems without it.
- Uninstall says "other package" for packages removed along with an app on Fedora, Arch and openSUSE, since these are often unused dependencies.

## [0.1.5](https://github.com/youxufkhan/preen/releases/tag/v0.1.5) (2026-12-22)

- Overview no longer breaks on systems where no disk is detected, such as containers.
- The comparison with Mole now covers its new Linux command-line version.

## [0.1.4](https://github.com/youxufkhan/preen/releases/tag/v0.1.4) (2026-12-22)

- Switching pages or closing the window no longer stops a clean or uninstall halfway; Preen asks you to wait or confirm.
- Batch uninstall: an app that another selected app's removal already takes with it is removed once, a failed removal skips only that app's leftovers, and a folder shared with a co-selected app is no longer reported as "also used by" it.
- Leftovers of an app that cannot be removed are no longer offered for removal.
- Cancelling a scan shows "Scan cancelled" instead of "Nothing to clean".
- Overview says "Healthy" only when nothing needs attention, and Maintenance names failed services by description and skips crashed desktop apps.
- `preen uninstall` explains that flags go before app ids, and accepts a repeated id once.
- Clean, Projects and Installers remove only the locations you reviewed instead of scanning again, so applying is instant and a folder that appeared after the review is left alone; system items are re-checked as root (`--from-plan`).
- Clean results appear row by row as each location is measured.
- Pages keep their results when you switch between them; after something is removed, other pages measure again when you open them. Overview shows when its "can be cleaned" figure was measured.
- Clean tells you which open apps hold back space ("Close Google Chrome to clean 14.4 GB more") and re-checks them just before removing.
- Busiest processes are grouped by name ("chrome ×6").
- Icons show on desktops without KDE's icon theme. Keyboard shortcuts: Ctrl+1 to Ctrl+9, F5 and Ctrl+F.
- The desktop app falls back to the Fusion style when the Plasma style package (qqc2-desktop-style) isn't installed, instead of not starting.
- The desktop package now depends on `qt6-svg-plugins`; without it no icon was drawn. It is built on Debian 13 against Qt 6.8, so it installs on Debian 13 as well as Ubuntu and Kubuntu 26.04.
- A desktop AppImage for Ubuntu 24.04 LTS and other systems with glibc 2.39 or newer. The installer puts it in `~/.local/bin` with a menu entry, and falls back to the command-line engine when a release has no AppImage. The AppImage also runs engine commands (`Preen.AppImage clean --dry-run`) and asks for your password through pkexec for system items.
- The command-line engine is now also built for arm64.
- Fedora, Arch and openSUSE: Uninstall lists apps from rpm and pacman packages and removes them with dnf, pacman or zypper after the same protected-package and dependency checks as apt (on openSUSE, a package that others need is refused). Clean offers the downloaded package cache and, on Fedora and Arch, unused dependency packages.
- An Arch PKGBUILD (`packaging/arch`) and a Fedora spec (`packaging/fedora`) that build against the distribution's own Qt and Kirigami.
- Moving to Trash works without `gio` (straight into the home Trash).
- **Disk** can show a folder as a map, where each tile's area is its size (List/Map toggle).
- **Startup** lists apps and your own background services that start at login; a switch turns one off or on again, without a password (`preen startup`).
- **Privacy** in Clean: browser history and cookies (Chrome, Chromium, Brave, Edge, Vivaldi, Opera, Firefox), the recent files list and terminal history. Never pre-selected, never part of `--all`, held back while the browser is open, and deleted permanently. Saved passwords, keys and certificates are never touched; Firefox history stays with its bookmarks.
- Overview's health figure and its heading now judge the same disk, and file bind mounts (inside containers) no longer show as disks.

## [0.1.3](https://github.com/youxufkhan/preen/releases/tag/v0.1.3) (2026-11-12)

- Select multiple apps in **Uninstall** and review their removal steps and leftovers together before confirming.
- Enable **User installed only** to hide protected apps and apps identified as system-installed from available APT, Ubuntu installer, and Snap records.
- Preview multiple apps from the command line with `preen uninstall --dry-run <id> <id>`.

## [0.1.2](https://github.com/youxufkhan/preen/releases/tag/v0.1.2) (2026-11-01)

- Added live scan progress to Clean, Projects, and Disk.
- Stabilized the Overview layout and added more detailed health, CPU, network, and battery indicators.
- Added app sorting by size, usage, or install date, plus configurable project folders.
- Fixed last-used estimates for app paths with spaces and horizontal scrolling on the mobile site.

## [0.1.1](https://github.com/youxufkhan/preen/releases/tag/v0.1.1) (2026-11-01)

- Hardened package-name and app-ID validation in the privileged helper and extended system-package protection to dependent removals.

## [0.1.0](https://github.com/youxufkhan/preen/releases/tag/v0.1.0) (2026-11-01)

- Initial release with cleaning, application uninstallation, disk and project analysis, installer cleanup, maintenance, and live system monitoring.
