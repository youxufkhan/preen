<div align="center">
  <img src="assets/preen-banner.svg" alt="Preen Banner" width="760" />
</div>

<br/>

<div align="center">
  <a href="https://www.patreon.com/c/youxufkhan" target="_blank" rel="noopener noreferrer">
    <img src="https://img.shields.io/badge/Support_on_Patreon-FF424D?style=for-the-badge&logo=patreon&logoColor=white" alt="Support on Patreon" />
  </a>
  <a href="https://preen.yousufkhan.uk/" target="_blank" rel="noopener noreferrer">
    <img src="https://img.shields.io/badge/Documentation-00e699?style=for-the-badge&logo=googlechrome&logoColor=04121a" alt="Documentation & Guide" />
  </a>
  <a href="https://github.com/youxufkhan/preen/releases/latest" target="_blank" rel="noopener noreferrer">
    <img src="https://img.shields.io/github/v/release/youxufkhan/preen?style=for-the-badge&color=38bdf8&label=Latest%20Release" alt="Latest Release" />
  </a>
</div>

<br/>

Clean, uninstall, analyze, and monitor Linux from one application. It is a desktop app with a full command line, runs on Debian, Ubuntu, Fedora, Arch and openSUSE, and is inspired by [Mole](https://github.com/tw93/mole).

- **Clean**: removes caches, logs, old snap versions, crash dumps, old kernels, browser and Electron app caches, and developer caches (uv, pnpm, npm, Bun, pip, Gradle, Cargo, Go).
- **Privacy** (in Clean): browser history and cookies, the recent files list and terminal history. Never pre-selected; saved passwords are never touched.
- **Uninstall**: removes apt, dnf, pacman, zypper, snap, Flatpak, and AppImage applications together with residual files. Configuration files remain unless specifically selected. Sort by name, size, least used or recently installed.
- **Disk**: inspects disk usage folder by folder, as a list or a map, and moves items to the Trash.
- **Projects**: removes rebuildable `node_modules`, `target`, `build`, `.venv`, and similar build directories from the folders you choose (**Folders…** in the app, or `preen purge --add-path`).
- **Installers**: cleans leftover `.deb`, `.rpm`, `.run`, `.AppImage`, and `.iso` files from Downloads and Desktop.
- **Maintenance**: rebuilds font and application menu caches, flushes DNS, configures snap retention, and checks systemd service health.
- **Startup**: turns apps and your own background services that start at login off and on.
- **Overview**: reports CPU load, memory distribution, disk throughput, network traffic, battery health, thermal sensors, and active processes.

Every removal is presented for review before execution. Nothing runs in the background.

See the [changelog](CHANGELOG.md) for release history.

## Interface and screenshots

| Overview & Telemetry | Clean Scan |
| :---: | :---: |
| <img src="assets/screenshots/01-overview.png" width="460" alt="Preen Overview" /> | <img src="assets/screenshots/02-clean.png" width="460" alt="Preen Clean" /> |
| CPU, memory, disk, network, and thermal telemetry | Reclaimable caches, logs, old kernels, and app leftovers |

| Application Uninstaller | Disk Space Explorer |
| :---: | :---: |
| <img src="assets/screenshots/03-uninstall.png" width="460" alt="Preen Uninstall" /> | <img src="assets/screenshots/04-disk.png" width="460" alt="Preen Disk Analyzer" /> |
| Removes apt, snap, Flatpak, and AppImage packages | Hierarchical folder sizes with Trash support |

| Project Build Folders | Downloaded Installers |
| :---: | :---: |
| <img src="assets/screenshots/05-projects.png" width="460" alt="Preen Projects Purge" /> | <img src="assets/screenshots/06-installers.png" width="460" alt="Preen Installers" /> |
| Cleans rebuildable `.next`, `.venv`, and `node_modules` folders | Finds leftover `.deb`, `.rpm`, and `.AppImage` packages |

| System Maintenance | Command Line Interface |
| :---: | :---: |
| <img src="assets/screenshots/07-maintenance.png" width="460" alt="Preen Maintenance" /> | <img src="assets/screenshots/00-cli.png" width="460" alt="Preen CLI" /> |
| Cache rebuilds, DNS flushes, and service diagnostics | Terminal dashboard with human-readable and `--json` outputs |

## How Preen compares

✅ yes · ◐ partly · ❌ no · – not applicable

| | Preen | BleachBit | btop | CCleaner | Mole |
|---|:-:|:-:|:-:|:-:|:-:|
| **Platform and interface** | | | | | |
| Runs on Linux | ✅ | ✅ | ✅ | ❌ Windows, macOS, Android | ✅ since November 2026 |
| Desktop app | ✅ KDE (Kirigami) | ✅ GTK | ❌ terminal | ✅ | ❌ terminal on Linux |
| Command line with JSON output | ✅ | ◐ no JSON | ❌ | ◐ a few switches | ◐ status, disk and history |
| Free and open source | ✅ GPL-3 | ✅ GPL-3 | ✅ Apache-2.0 | ❌ freemium | ✅ GPL-3 |
| **Cleaning** | | | | | |
| App caches, logs, temp files, Trash | ✅ | ✅ | ❌ | ✅ | ✅ |
| Browser caches | ✅ | ✅ | ❌ | ✅ | ✅ |
| Browser privacy data (cookies, history, passwords) | ◐ never passwords | ✅ | ❌ | ✅ | ❌ |
| Developer caches (npm, pnpm, uv, pip, Gradle, Cargo, Go) | ✅ | ❌ | ❌ | ❌ | ✅ |
| Package manager leftovers | ✅ apt, dnf, pacman, zypper, snaps | ◐ apt, snaps; no kernels | ❌ | – | ◐ pacman, apt; no kernels |
| Project build folders (`node_modules`, `target`, `.venv`) | ✅ | ❌ | ❌ | ❌ | ✅ |
| Downloaded installer files | ✅ | ❌ | ❌ | ❌ | ❌ |
| Preview before deleting | ✅ | ✅ | – | ✅ | ✅ |
| Shred files, wipe free space | ❌ | ✅ | ❌ | ✅ | ❌ |
| **Apps** | | | | | |
| Uninstall apps with their leftovers | ✅ apt, dnf, pacman, zypper, snap, Flatpak, AppImage | ❌ | ❌ | ◐ runs the app's own uninstaller | ✅ pacman, AUR, apt, snap, Flatpak, AppImage |
| Startup apps manager | ✅ | ❌ | ❌ | ✅ | ◐ reports broken entries |
| Software updater | ❌ | ❌ | ❌ | ✅ paid | ❌ |
| **Disk and system** | | | | | |
| Disk usage explorer | ✅ | ❌ | ❌ | ✅ | ✅ |
| Duplicate file finder | ❌ | ❌ | ❌ | ✅ | ❌ |
| Live CPU, memory, disk and network | ✅ | ❌ | ✅ | ❌ | ✅ |
| Process list and control | ◐ busiest processes, no kill | ❌ | ✅ tree view, signals | ❌ | ◐ busiest processes |
| GPU stats | ❌ | ❌ | ✅ | ❌ | ✅ |
| Temperatures and battery health | ✅ | ❌ | ✅ | ❌ | ✅ |
| Maintenance (DNS, font and menu caches, SSD trim) | ✅ | ❌ | ❌ | ◐ Windows registry | ◐ font and menu caches; reports SSD trim |

The CCleaner column is the Windows version. The Mole column is its Linux command-line tool, version 0.10.0. Checked December 2026.

Preen does not do secure wiping, duplicate files, process control or GPU stats. Use BleachBit for wiping and btop for process control. If you prefer a terminal menu or want GPU stats, try Mole.

## Install

One-line installer. It installs the `.deb` on Debian 13 and Ubuntu or Kubuntu 26.04 and newer, and the AppImage on Ubuntu 24.04, Fedora, Arch, openSUSE and other systems with glibc 2.39 or newer. Servers, older systems and arm64 get the command-line engine (`--cli` forces it):

```bash
curl -fsSL https://preen.yousufkhan.uk/install.sh | sh
```

Or install the package manually on Debian 13, or Ubuntu or Kubuntu 26.04 or newer (it needs Qt 6.8 and KDE Kirigami 6):

```bash
wget https://github.com/youxufkhan/preen/releases/download/v0.1.7/preen_0.1.7_amd64.deb
sudo apt install ./preen_0.1.7_amd64.deb
```

On Fedora 43 or newer (x86_64 and arm64), install from [COPR](https://copr.fedorainfracloud.org/coprs/youxufkhan/preen/), so `dnf upgrade` also updates Preen:

```bash
sudo dnf copr enable youxufkhan/preen
sudo dnf install preen
```

A Flatpak (x86_64) is also on the [releases page](https://github.com/youxufkhan/preen/releases). It is not on Flathub and does not update itself. It needs full access to your system to clean it, so the sandbox does not protect you. Install it system-wide, because a `--user` install cannot do admin actions:

```bash
flatpak install --system ./Preen-0.1.7-x86_64.flatpak
flatpak run uk.yousufkhan.preen
```

Tested on Fedora 45 KDE only. Removing system packages is untested on atomic desktops such as Kinoite and Bazzite.

Elsewhere, download the AppImage or the command-line engine (`preen-linux-amd64`, `preen-linux-arm64`) from the [releases page](https://github.com/youxufkhan/preen/releases), or build from source (see Build below). Arch users can build the desktop app with `makepkg -si` from `packaging/arch/PKGBUILD`. The Arch and Fedora packages use the distribution's own Qt and Kirigami. Uninstall and Clean understand dnf, pacman and zypper as well as apt.

Then open **Preen** from the app menu, or use the terminal:

```bash
preen clean --dry-run        # see what would be removed
preen clean                  # remove the selected items (asks first)
preen uninstall --list --sort used   # installed apps, least used first (or: size, installed)
preen uninstall --dry-run apt:btop   # flags go before app ids
preen analyze ~              # what uses space in your home folder
preen status --watch         # live dashboard
preen purge --dry-run        # build folders in your projects
preen purge --add-path ~/code   # also search ~/code (see: --paths, --remove-path)
preen installer --dry-run    # installer files in Downloads
preen optimize               # maintenance and health checks
preen startup                # what starts at login (--disable <id>, --enable <id>)
preen history                # what Preen removed
```

Every command that removes something accepts `--dry-run`, `--yes`, `--json`, `--all` (also select items marked review; never personal data) and `--only <id>`.

`clean`, `purge` and `installer` save each dry run as a plan, and `--json` reports its id. `--yes --from-plan <id>` removes only the locations in that list, without scanning again; system items are re-checked as root. The desktop app applies this way, so a folder that appears after you review is left alone (a reviewed folder is still removed whole). A plan works once and expires after a day.

In the desktop app, Ctrl+1 to Ctrl+9 open the pages, F5 scans again, and Ctrl+F searches apps in Uninstall.

## Safety

Preen is built with AI coding assistance. The rules below are enforced in code and covered by tests, and `--dry-run` shows what any command would remove.

- Every delete goes through one check (`internal/safe`). It refuses system folders, top-level folders, your home folder, `~/.ssh`, `~/.gnupg`, keyrings, browser password and cookie files, and symlinks that lead into any of them. A fuzz test guards it. Inside browser profiles, Clean removes cache folders; history and cookies appear only under Privacy, are never pre-selected or part of `--all`, and go through a second check (`safe.ValidatePrivacy`) that accepts only those named files. Saved passwords, keys and certificates are refused by both checks. A whole profile folder is only moved to the Trash if you select it yourself (Uninstall settings and data, or Disk).
- Preen never runs as root. System items go through `pkexec preen helper <action>`, which accepts only a fixed list of named actions and re-checks each one. Removing a package that would take a desktop metapackage or a system package with it is refused.
- Apps that are running are skipped: Chrome, Electron apps, Firefox and Gradle are detected through their lock files or processes, at scan time and again just before removal.
- Uninstall leftovers and Disk deletions go to the Trash. Clean, Projects and Installers delete permanently, as Mole does.
- Sizes count only space that would really be freed. A cache whose files are hard-linked into projects (uv, pnpm, Bun) is not over-reported.
- Every removal is logged to `~/.local/state/preen/operations.log` (see `preen history`). `PREEN_NO_OPLOG=1` turns the log off.
- Never clean something: add its path, or an item id such as `apt-cache`, to `~/.config/preen/whitelist`. If that file can't be read, Preen stops.
- Choose project folders: list them, one per line, in `~/.config/preen/purge_paths`.

## Build

```bash
sudo apt install golang-go g++ pkg-config qt6-base-dev qt6-declarative-dev
make            # build/preen (engine) and build/preen-gui (Kirigami GUI)
make test       # Go tests, including the delete-safety fuzz seeds
make deb        # build/preen_<version>_amd64.deb
```

Release builds: the `.deb` is built on Debian 13 (Qt 6.8, the oldest Qt the app supports) so it also installs on newer releases. `packaging/appimage/build.sh` builds the AppImage in an `ubuntu:24.04` container with Qt 6.8 and Kirigami built from source. Pushing a `v*` tag runs both, plus the CLI for amd64 and arm64, and opens a draft release (`.github/workflows/release.yml`).

Layout:

- `*.go`: the engine, using only the Go standard library. There is one file per command, plus `engine.go` (events, sizes, plan runner) and `helper.go` (root actions).
- `internal/safe`: the delete validator.
- `gui/`: about 100 lines of C++ that run `preen <cmd> --json` and pass each JSON line to QML, plus the Kirigami pages in `gui/qml`.
- `packaging/`: the desktop file, polkit policy and Debian control file.

`PREEN_PAGE=clean PREEN_SCREENSHOT=out.png QT_QPA_PLATFORM=offscreen build/preen-gui` renders a page to a PNG without opening a window.

## License

GPL-3.0. Preen is an independent project and is not affiliated with Mole.

## Website hosting

The documentation is hosted on Cloudflare Pages at
[preen.yousufkhan.uk](https://preen.yousufkhan.uk/). The `preen` Pages project
builds pushes to `main` with `python3 packaging/build-web.py` and publishes
`dist/web`.

To preview locally:

```sh
python3 packaging/build-web.py
python3 -m http.server -d dist/web 8000
```

GitHub Pages at `https://youxufkhan.github.io/preen/` serves a redirect that
preserves paths, query strings, and section anchors. The legacy `install.sh`
remains available for existing curl commands. The Pages workflow waits for the
same commit to be live on Cloudflare before publishing the redirect.
The custom domain belongs to Cloudflare Pages; do not assign it to GitHub Pages.
