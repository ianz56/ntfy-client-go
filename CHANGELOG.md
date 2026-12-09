# Changelog & Release Checklists

All notable changes to `ntfy-client-go` are documented in this file.

---

## [Unreleased on `fix/v1.0.2-stability`]

### Added & Fixed
- **Core Stability (`ntfy.go`, `subscriptions.go`, `config_store.go`, `main.go`):**
  - Eliminated HTTP stream reader goroutine leaks, `bufio.Scanner` buffer reuse races, and 64 KiB payload truncation (raised to 4 MiB).
  - Added dedicated `http.Transport` timeouts, URL/topic normalization, and `http`/`https` click-URL validation (`notify_common.go`).
  - Protected `config.json` against empty/corrupt JSON overwrites with `.corrupt.bak` preservation and atomic writes (including Windows sharing-violation retry).
  - Added `SubscriptionManager` with deduplication, synchronized `Reload()`/`Stop()`, jittered backoff, redacted topic logging, content-hashed `watchConfig`, and graceful shutdown.
- **Windows (`*_windows.go`, `installer/wix/Package.wxs`):**
  - Preserved native `lxn/walk` Settings UI (with validation and corrupt config protection), Windows Toast notifications, idempotent `RemoveAutoRun`, and WiX v5 MSI packaging.
- **Linux (`*_linux.go`):**
  - Integrated native GTK-3 Settings UI (with shared Go validation and corrupt config protection), D-Bus `org.freedesktop.Notifications` + `notify-send` fallback, and XDG autostart (`~/.config/autostart/ntfy-client.desktop`).
  - Added Linux D-Bus, XDG autostart, and headless `xvfb-run` verification.
- **macOS (`*_darwin.go`, `packaging/macos/`):**
  - Implemented native Cocoa (`AppKit`) Settings UI, `UNUserNotificationCenter` (bundled) + safe `argv`-based `osascript` fallback, LaunchAgent user autostart (`~/Library/LaunchAgents/com.ianz56.ntfy-client.plist`), and `.app` bundle (`Info.plist` + `ntfy-client.icns`) for `amd64` and `arm64`.
- **CI/CD (`.github/workflows/`):**
  - Selective PR/manual CI across `ubuntu-latest`, `windows-latest`, and `macos-latest`.
  - Strict tag-gated release pipeline producing Windows (`.exe` + `.msi`), Linux (`.tar.gz`), macOS (`amd64` + `arm64` `.zip`), and `SHA256SUMS.txt`.

### Remaining Verification Before Public Release
- [ ] Execute native Windows 10/11 runtime verification (System Tray, `lxn/walk` UI, Toast notifications, Registry autorun) and WiX v5 MSI install/upgrade/uninstall tests on `windows-latest` / Windows 10/11.
- [ ] Execute native macOS runner verification (`macos-latest`) for Cocoa Settings UI, `UNUserNotificationCenter`, LaunchAgent, and `.app` bundle launch.
- [ ] Merge `fix/v1.0.2-stability` to `master` via PR and tag release with owner approval.
