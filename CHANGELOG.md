# Changelog & Release Checklists

All notable changes to `ntfy-client-go` are documented in this file.

---

## [v1.0.2] — Stability, Reliability & Bug Fixes (In Progress on `fix/v1.0.2-stability`)

### Fixed
- **Build / Assets:** Tracked missing `icon.png` asset required by `//go:embed icon.png` and updated `.gitignore`.
- **HTTP Streaming (`ntfy.go`):**
  - Eliminated reader goroutine leaks on context cancellation, watchdog expiration, and EOF by cancelling the stream context, closing `resp.Body`, and waiting for reader goroutine exit.
  - Eliminated `bufio.Scanner` buffer reuse data races by copying each scanned line before sending on the channel.
  - Increased `bufio.Scanner` max token size from 64 KiB to 4 MiB for large notification payloads.
  - Added dedicated `http.Client` / `http.Transport` with explicit dial, TLS handshake, and response header timeouts (with `Client.Timeout = 0` for long-lived streams).
  - Normalized server URLs (trimming trailing slashes without altering custom self-hosted subpaths) and validated topic names.
- **Configuration Safety (`config_store.go`):**
  - Stopped returning empty config slices on JSON parse errors or empty files; now returns an explicit error and preserves a `.corrupt.bak` backup.
  - Implemented atomic config writes (`temp` file + `Sync` + `Chmod 0600` + `Rename`).
  - Checked `os.MkdirAll` and filesystem errors instead of ignoring them.
- **Subscription Lifecycle (`subscriptions.go`, `main.go`):**
  - Added `SubscriptionManager` to deduplicate normalized `server/topic` entries and prevent orphaned workers.
  - Ensured `Reload()` cancels old workers and waits for `WaitGroup` completion before starting new workers (no overlapping workers or duplicate notifications).
  - Added +/- 20% jitter to exponential reconnection backoff (1s to 120s).
  - Replaced modtime-only config polling with SHA-256 content-hashed `watchConfig` that ignores partial/corrupt writes.
  - Added graceful shutdown on Tray **Exit** and `SIGINT`/`SIGTERM` instead of abrupt `os.Exit(0)`.
  - Redacted topic names in application logs (`my***ic`) to avoid leaking bearer-like topic secrets.
- **Security & Windows UI (`notify_common.go`, `notify_windows.go`, `settings_ui_windows.go`, `config_windows.go`):**
  - Validated notification `click` URLs to allow only `http://` and `https://` schemes and stripped NUL bytes from toast text.
  - Added server URL & topic validation and normalized duplicate detection in the Win32 Settings UI, plus error dialog protection when `config.json` fails to parse.
  - Made `RemoveAutoRun()` idempotent when the registry entry is already absent.

### Release Checklist — `v1.0.2`
- [x] Fix HTTP streaming goroutine leaks, buffer reuse, scanner limits, and URL normalization
- [x] Fix duplicate subscriptions, reload overlap, backoff jitter, and graceful shutdown
- [x] Fix config corruption overwrite and implement atomic writes
- [x] Add comprehensive unit & integration tests (`go test -race ./...`, `go vet ./...`)
- [x] Verify Windows cross-compilation (`GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui"`)
- [ ] Run native Windows 10/11 runtime verification (Tray, Walk UI, Toast notifications, Registry autorun)
- [ ] Merge `fix/v1.0.2-stability` to `master` via PR and tag `v1.0.2` (with owner approval)

---

## [v1.1.0] — Professional Windows Distribution (Planned)

### Prepared Artifacts
- WiX v5 installer definition: [`installer/wix/Package.wxs`](installer/wix/Package.wxs)
  - Per-machine `Program Files` installation with `MajorUpgrade` and downgrade protection
  - Start Menu shortcut with `System.AppUserModel.ID = ntfy-client`
  - `util:CloseApplication` to gracefully close running `ntfy-client.exe` during upgrade/uninstall
  - Preserves `%APPDATA%\ntfy-client\config.json` across install, upgrade, repair, and uninstall
- GitHub Actions workflows: [`.github/workflows/ci.yml`](.github/workflows/ci.yml) and [`.github/workflows/release.yml`](.github/workflows/release.yml)

### Release Checklist — `v1.1.0`
- [x] Author WiX v5 `Package.wxs` and GitHub Actions release workflow
- [ ] Build and test `ntfy-client-windows-amd64.msi` on Windows 10/11 (fresh install, upgrade from older version, repair, uninstall)
- [ ] Verify Start Menu shortcut and Windows Toast AppUserModelID attribution
- [ ] Verify `%APPDATA%\ntfy-client\config.json` is preserved on upgrade and uninstall
- [ ] Verify `SHA256SUMS.txt` generation and optional Authenticode code signing

---

## [v1.2.0] — Cross-Platform Expansion (Planned)

### Release Checklist — `v1.2.0`
- [ ] Audit `origin/feat/linux-support` against `v1.0.2`/`v1.1.0` core (`ntfy.go`, `subscriptions.go`, `config_store.go`)
- [ ] Integrate Linux D-Bus notifications, GTK-3 settings UI, and XDG autostart without regressing Windows
- [ ] Add Linux CI build & tests and cross-platform configuration documentation
