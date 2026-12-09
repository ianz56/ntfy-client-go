# Changelog

All notable changes to `ntfy-client-go` are documented in this file.

---

## [v1.0.2] — 2026-12-09

### Added & Fixed
- **Core Stability & Security (`ntfy.go`, `subscriptions.go`, `config_store.go`, `main.go`):**
  - Eliminated HTTP stream reader goroutine leaks, `bufio.Scanner` buffer reuse races, and 64 KiB payload truncation (raised to 4 MiB).
  - Added dedicated `http.Transport` timeouts, URL/topic normalization, and `http`/`https` click-URL allowlisting (`notify_common.go`).
  - Protected `config.json` against empty/corrupt JSON overwrites with `.corrupt.bak` preservation and atomic writes (including Windows sharing-violation retry).
  - Added `SubscriptionManager` with deduplication, synchronized `Reload()`/`Stop()`, jittered backoff, redacted topic logging, content-hashed `watchConfig`, and graceful shutdown.
  - Added `SettingsProcessManager` (`settings_process.go`) to prevent duplicate `-ui-mode` Settings helpers and cleanly terminate open Settings windows on Exit.
  - Made the system tray / menu bar optional with a background event-loop fallback (`tray_loop_darwin.go`, `tray_loop_other.go`) so subscriptions and native notifications continue operating even if the tray is unavailable.
- **Windows (`*_windows.go`, `installer/wix/Package.wxs`):**
  - Preserved native `lxn/walk` Settings UI (with validation and corrupt config protection), Windows Toast notifications, idempotent `RemoveAutoRun`, and WiX v5 MSI packaging (`ntfy-client-windows-amd64.msi`) preserving `%APPDATA%\ntfy-client\config.json`.
- **Linux (`*_linux.go`):**
  - Integrated native GTK-3 Settings UI (with shared Go validation and corrupt config protection), D-Bus `org.freedesktop.Notifications` + `notify-send` fallback, and XDG autostart (`~/.config/autostart/ntfy-client.desktop`).
  - Added Linux D-Bus, XDG autostart, and headless `xvfb-run` GTK smoke tests.
- **macOS (`*_darwin.go`, `packaging/macos/`):**
  - Implemented native Cocoa (`AppKit`) Settings UI (fixing `NSWindow` `releasedWhenClosed` under MRC), `UNUserNotificationCenter` (with synchronous `NSString` conversion) + `argv`-safe `osascript` fallback, opt-in LaunchAgent autostart (`~/Library/LaunchAgents/com.ianz56.ntfy-client.plist`), native Cocoa menu bar integration (`tray_darwin.go`), and universal `x86_64` + `arm64` `.app` bundle (`ntfy-client-macos-universal.zip`).
- **CI/CD (`.github/workflows/`):**
  - Three-platform PR/manual CI (`ubuntu-latest`, `windows-latest`, `macos-latest`) and tag-gated release pipeline producing `ntfy-client-windows-amd64.exe`, `ntfy-client-windows-amd64.msi`, `ntfy-client-linux-amd64.tar.gz`, `ntfy-client-macos-universal.zip`, and `SHA256SUMS.txt`.

### Known Limitations
- **Unsigned / Unnotarized Binaries:** Windows `.exe`/`.msi` are not Authenticode-signed (SmartScreen warning), and macOS `ntfy-client.app` is only ad-hoc signed and not notarized (Gatekeeper prompt on first launch).
- **Linux Runtime Dependencies:** `ntfy-client-linux-amd64.tar.gz` dynamically links to `glibc` and GTK-3 (`libgtk-3.so.0`) and requires a D-Bus session bus / notification daemon.
- **Interactive Desktop Testing:** Automated CI verifies compilation, unit/race tests, Linux `xvfb-run` GTK initialization, and `dbus-daemon` integration; interactive Windows MSI install/upgrade/uninstall and desktop GUI sessions depend on user/maintainer testing.
- **Topic Authentication:** Authenticated ntfy topics (Basic/Bearer tokens) are not yet supported.
