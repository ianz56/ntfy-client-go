# ntfy-client-go (Windows Desktop Client)

A lightweight, standalone Windows desktop client (`ntfy-client.exe`) for [ntfy.sh](https://ntfy.sh) and self-hosted ntfy servers, written in Go. It maintains long-lived HTTP JSON streams in the background, displays native Windows Toast notifications, and runs silently in the System Tray.

It includes a native Win32 GUI settings window (powered by `lxn/walk`) to manage topic subscriptions and Windows Startup integration—no Electron, WebView, or browser runtime required.

---

## Features

- **Native Windows Toasts:** Windows 10/11 notifications via `go-toast/toast` with safe `http`/`https` click-URL validation.
- **Native Win32 Settings UI:** Lightweight dialog (`-ui-mode` subprocess) to add, validate, deduplicate, and remove subscriptions.
- **System Tray Integration:** Runs in the background with right-click menu (**Settings** / **Exit**) and graceful shutdown.
- **Resilient Streaming:** Long-lived HTTP streaming with a 75-second idle watchdog, 4 MiB message buffer, and exponential backoff with jitter.
- **Safe Config Persistence:** Atomic writes (`temp` + `fsync` + `rename`) and corruption protection with `.corrupt.bak` preservation.
- **Single-Instance Lock:** Prevents duplicate background daemons via `127.0.0.1:48992`.
- **Self-Host Support:** Works with `https://ntfy.sh` and custom self-hosted URLs (including subpaths such as `https://example.com/ntfy`).

---

## Architecture

- [`main.go`](main.go): Entry point, CLI flags, single-instance TCP lock, signal handling, system tray lifecycle, and graceful shutdown.
- [`ntfy.go`](ntfy.go): HTTP JSON streaming (`SubscribeWithContext`), URL/topic validation, 4 MiB scanner buffer, idle watchdog, and goroutine-safe cancellation.
- [`subscriptions.go`](subscriptions.go): `SubscriptionManager` (deduplication, synchronized reload without overlapping workers, jittered exponential backoff, redacted topic logging, content-hashed config watcher).
- [`config_store.go`](config_store.go): Configuration path resolution, atomic writes, corruption detection/backup, and subscription normalization.
- [`config_windows.go`](config_windows.go): Windows Registry Startup (`HKCU\Software\Microsoft\Windows\CurrentVersion\Run`) helpers.
- [`notify_common.go`](notify_common.go) & [`notify_windows.go`](notify_windows.go): Click URL scheme allowlist (`http`/`https`), text sanitization, and Windows Toast delivery.
- [`settings_ui_windows.go`](settings_ui_windows.go): Native Win32 settings dialog using `lxn/walk`.
- [`sys_windows.go`](sys_windows.go): Windows console detachment (`FreeConsole`) and `-ui-mode` subprocess launch (`CREATE_NO_WINDOW`).
- [`installer/wix/Package.wxs`](installer/wix/Package.wxs): WiX v5 MSI installer definition (prepared for `v1.1.0`; requires Windows runner verification).

---

## Configuration Location

User subscriptions are stored at:

```
%APPDATA%\ntfy-client\config.json
```

If `config.json` is corrupted or empty, the client refuses to overwrite it, preserves a `.corrupt.bak` copy on parse errors, and alerts the user in the Settings UI.

---

## How to Build from Source

Ensure you have [Go 1.26+](https://go.dev/dl/) installed.

### Windows (Native)

1. Install `rsrc` to embed the Windows application manifest (Common Controls 6.0 & DPI awareness):
   ```pwsh
   go install github.com/akavel/rsrc@latest
   rsrc -manifest ntfy-client.exe.manifest -o rsrc_windows.syso
   ```
2. Build the GUI executable:
   ```pwsh
   go build -ldflags="-H windowsgui" -o ntfy-client.exe .
   ```

### Cross-Compiling Windows Executable from Linux

```bash
GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui" -o ntfy-client-windows-amd64.exe .
```

### Running Tests (Development)

Core streaming, subscription lifecycle, config persistence, and notification validation tests run with the race detector on Linux/macOS/Windows:

```bash
go test -race -v ./...
go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
```

---

## Installation & Usage

### Portable Executable

1. Download `ntfy-client-windows-amd64.exe` (or build from source).
2. Run `ntfy-client.exe`.
3. Right-click the bell icon in the System Tray and select **Settings** (or double-click `ntfy-client.exe` again while the daemon is running).
4. Add your server URL and topic, then click **Save & Apply**.

### CLI Flags

- `-ui-mode`: Opens the native Settings window and exits.
- `-autorun`: Registers the executable in Windows Startup (`HKCU\...\Run`).
- `-no-autorun`: Removes the Windows Startup registry entry.

### Windows MSI Installer (Upcoming in `v1.1.0`)

A WiX v5 installer definition is prepared at `installer/wix/Package.wxs` (with Start Menu shortcut, `System.AppUserModel.ID`, and `MajorUpgrade`). It is not yet runtime-verified on Windows; see [CHANGELOG.md](CHANGELOG.md) for release readiness status.

---

## Uninstallation

1. Right-click the System Tray bell icon and click **Exit**.
2. If Windows Startup was enabled, run:
   ```pwsh
   .\ntfy-client.exe -no-autorun
   ```
3. Delete `ntfy-client.exe` (or uninstall via **Apps & Features** once MSI `v1.1.0` is released).
4. Optionally remove `%APPDATA%\ntfy-client\config.json` if you no longer want to keep your saved subscriptions.

---

## Troubleshooting

- **Settings window fails to open:** Ensure `ntfy-client.exe.manifest` was embedded via `rsrc` when building from source.
- **Corrupted `config.json`:** Check `%APPDATA%\ntfy-client\config.json` and `config.json.corrupt.bak` to recover your topics.
- **No notifications arriving:** Verify your server URL (`https://...`) and topic name in Settings; check that Windows Focus Assist / Do Not Disturb is not suppressing toasts.

---

## Known Limitations

- **Windows runtime verification:** Native Win32 GUI (`lxn/walk`), Windows Toast notifications, and Registry autorun require a native Windows 10/11 environment for runtime testing.
- **Linux desktop support:** Native Linux GTK-3 / D-Bus support (currently on branch `feat/linux-support`) is planned for `v1.2.0` after audit and stabilization.
- **Authentication:** Authenticated ntfy topics (Basic/Bearer tokens) are not yet supported.

---

## Release Notes

See [CHANGELOG.md](CHANGELOG.md) for detailed release notes and the `v1.0.2`, `v1.1.0`, and `v1.2.0` checklists.
