# ntfy-client-go

A lightweight, native desktop client for [ntfy.sh](https://ntfy.sh) and self-hosted ntfy servers, written in Go. It maintains long-lived HTTP JSON streams in the background, displays native OS notifications, and runs silently in the System Tray / macOS Menu Bar.

It uses native platform UI toolkits—Win32 Common Controls (`lxn/walk`) on Windows, GTK-3 on Linux, and Cocoa (`AppKit`) on macOS—without Electron, WebView, or browser runtimes.

---

## Feature Parity Matrix

| Feature | Windows 10/11 | Linux (X11/Wayland) | macOS (Intel & Apple Silicon) |
|---|---|---|---|
| **System Tray / Menu Bar** | `Shell_NotifyIconW` (`gogpu/systray`) | StatusNotifierItem D-Bus (`gogpu/systray`) | `NSStatusBar` (`gogpu/systray`) |
| **Native Notifications** | Windows Toast (`go-toast/toast`) | D-Bus `org.freedesktop.Notifications` + `notify-send` fallback | `UNUserNotificationCenter` (`.app`) + `osascript` fallback |
| **Click URL Validation** | `http`/`https` allowlist | `http`/`https` allowlist + `xdg-open` | `http`/`https` allowlist |
| **Settings UI** | Native Win32 (`lxn/walk`) | Native GTK-3 (`-ui-mode` subprocess) | Native Cocoa `AppKit` (`-ui-mode` subprocess) |
| **Autostart** | `HKCU\...\Run` Registry | XDG `~/.config/autostart/ntfy-client.desktop` | User LaunchAgent `~/Library/LaunchAgents/com.ianz56.ntfy-client.plist` |
| **Config Persistence** | Atomic write + `.corrupt.bak` | Atomic write + `.corrupt.bak` | Atomic write + `.corrupt.bak` |
| **Packaging** | `.exe` + WiX v5 `.msi` | `.tar.gz` | `.app` in `.zip` (`amd64` & `arm64`) |
| **Code Signing** | Unsigned (no Authenticode cert) | N/A | Unsigned / Not notarized (Gatekeeper prompt) |

---

## Configuration File Location

| OS | Path |
|---|---|
| **Windows** | `%APPDATA%\ntfy-client\config.json` |
| **Linux** | `$XDG_CONFIG_HOME/ntfy-client/config.json` (default `~/.config/ntfy-client/config.json`) |
| **macOS** | `~/Library/Application Support/ntfy-client/config.json` |

If `config.json` is corrupted or empty, the client refuses to overwrite it, preserves a `.corrupt.bak` copy on parse errors, and alerts the user in the Settings UI.

---

## Installation & Usage

### Windows (10 / 11, AMD64)

1. Download `ntfy-client-windows-amd64.exe` (portable) or `ntfy-client-windows-amd64.msi` (installer) from Releases.
2. **Unsigned Binary Notice:** Windows SmartScreen may warn because the executable/MSI is not Authenticode-signed.
3. Run `ntfy-client.exe` (or launch **ntfy Client** from the Start Menu if installed via MSI).
4. Right-click the bell icon in the System Tray and click **Settings** (or double-click `ntfy-client.exe` again) to add your server URL and topic.
5. **Uninstall:** Exit from the tray, optionally run `ntfy-client.exe -no-autorun`, and uninstall via **Apps & Features** (MSI) or delete `ntfy-client.exe`. `%APPDATA%\ntfy-client\config.json` is preserved.

### Linux (AMD64)

**Runtime Dependencies:**
- GTK-3 (`libgtk-3-0`, `libgdk-pixbuf-2.0-0`, `libglib2.0-0`, `libcairo2`)
- D-Bus session bus (`dbus-user-session`) and a desktop notification daemon (plus optional `libnotify-bin` for `notify-send` fallback)
- A System Tray / StatusNotifierItem host (e.g., KDE Plasma, XFCE, or GNOME with the *AppIndicator and KStatusNotifierItem Support* extension)

*Note: `ntfy-client-linux-amd64.tar.gz` is built on Ubuntu 24.04 (`glibc` + `libgtk-3.so.0`) and is not a universal static binary for musl or older glibc distributions.*

1. Extract `ntfy-client-linux-amd64.tar.gz`:
   ```bash
   tar -xzf ntfy-client-linux-amd64.tar.gz
   cd ntfy-client-linux-amd64
   ./ntfy-client
   ```
2. Right-click the tray icon and select **Settings** to configure topics and XDG autostart.
3. **Uninstall:** Exit from the tray, run `./ntfy-client -no-autorun` to remove `~/.config/autostart/ntfy-client.desktop`, and delete the extracted folder.

### macOS — Intel (`amd64`)

1. Download `ntfy-client-macos-amd64.zip` (macOS 11.0+).
2. Unzip and move `ntfy-client.app` to `/Applications`.
3. **Unsigned App Notice:** Because `ntfy-client.app` is unsigned and not notarized, macOS Gatekeeper may block first launch. Right-click `ntfy-client.app` -> **Open** (or allow it in **System Settings -> Privacy & Security**).
4. Grant Notification permissions when prompted so `UNUserNotificationCenter` can display alerts.
5. **Uninstall:** Click **Exit** in the menu bar icon, run `/Applications/ntfy-client.app/Contents/MacOS/ntfy-client -no-autorun` to unload/remove `~/Library/LaunchAgents/com.ianz56.ntfy-client.plist`, and delete `ntfy-client.app`.

### macOS — Apple Silicon (`arm64`)

1. Download `ntfy-client-macos-arm64.zip` (macOS 11.0+, M1/M2/M3/M4).
2. Follow the same installation, Gatekeeper, notification permission, and uninstall steps as macOS Intel above.

---

## CLI Flags

- `-ui-mode`: Opens the native Settings window and exits.
- `-autorun`: Registers the executable in OS startup.
- `-no-autorun`: Removes the OS startup entry.

---

## How to Build from Source

Ensure you have [Go 1.26+](https://go.dev/dl/) installed.

- **Windows:**
  ```pwsh
  go install github.com/akavel/rsrc@latest
  rsrc -manifest ntfy-client.exe.manifest -o rsrc_windows.syso
  go build -ldflags="-H windowsgui" -o ntfy-client.exe .
  ```
- **Linux** (requires `libgtk-3-dev` and `pkg-config`):
  ```bash
  go build -o ntfy-client .
  ```
- **macOS** (requires Xcode Command Line Tools):
  ```bash
  CGO_ENABLED=1 go build -o ntfy-client .
  ```

### Running Tests

```bash
go test -race -v ./...
go vet ./...
```

---

## Troubleshooting & Known Limitations

- **GNOME Tray Icon Missing:** GNOME Shell does not include a built-in StatusNotifierItem tray; install the AppIndicator extension.
- **macOS Gatekeeper Warning:** Unsigned builds require right-click -> **Open** on first run.
- **Notifications Not Appearing:** Check Windows Focus Assist, macOS Notification Center permissions, or Linux desktop notification daemon status.
- **Authentication:** Authenticated ntfy topics (Basic/Bearer tokens) are not yet supported.
- **Runtime Verification Status:** Core streaming, config, subscription lifecycle, Linux D-Bus/XDG, and headless GTK-3 initialization have been tested on Linux; native Windows 10/11 GUI/MSI and native macOS AppKit/UserNotifications runtime behavior require execution on their respective OSes/GitHub-hosted runners.

---

## Release Notes

See [CHANGELOG.md](CHANGELOG.md) for release notes and checklists.
