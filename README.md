# Cross-Platform ntfy Client (Go, Native GUI, System Tray)

A lightweight, portable, and standalone client for [ntfy.sh](https://ntfy.sh) written in Go, supporting both **Linux** and **Windows**. It listens to messages from a `ntfy` server in real-time, displays them as native desktop notifications, and runs silently in the background with a System Tray icon.

It features a fast, native GUI settings panel (powered by native GTK-3 on Linux and native Win32 `walk` on Windows) to easily manage multiple subscriptions and toggle autostart settings without any webview, HTML, or browser engine overhead.

---

## Features

- 🔔 **Native Desktop Notifications:**
  - **Linux:** Native D-Bus notifications (`org.freedesktop.Notifications`) supporting action clicks (`xdg-open`) and fallback to `notify-send`.
  - **Windows:** Clean Windows 10/11 system notifications built using `go-toast/toast`.
- 🎨 **100% Native GUI Settings:**
  - **Linux:** Native GTK-3 dialog with table view, inputs, and validation.
  - **Windows:** Native Win32 dialog powered by `lxn/walk`.
  - **Strictly No Web Technologies:** Zero HTML, webviews, Electron, or browser engines.
- ⚙️ **System Tray Integration:** Runs silently in the background with a tray icon. Double-clicking or launching a second instance opens settings directly; right-click menu provides Settings and Exit.
- 🚀 **Auto Run on Boot:**
  - **Linux:** XDG Autostart desktop entry (`~/.config/autostart/ntfy-client.desktop`).
  - **Windows:** Windows Startup Registry (`HKCU\Software\Microsoft\Windows\CurrentVersion\Run`).
- 🌐 **Self-Host Support:** Works seamlessly with the public `ntfy.sh` server or custom *self-hosted* instances.
- 🔒 **Single Instance Lock:** Prevents multiple running background processes by holding a single local loopback TCP port lock.

---

## Project Structure

- **[main.go](file:///home/ianperd/project/ntfy-client-go/main.go)**: Entry point, process lock, tray initialization, system tray run loop, and background subscription management.
- **[config_common.go](file:///home/ianperd/project/ntfy-client-go/config_common.go)**: Cross-platform config path resolution (XDG on Linux, AppData on Windows) and JSON persistence.
- **[config_linux.go](file:///home/ianperd/project/ntfy-client-go/config_linux.go)**: Linux XDG desktop autostart implementation.
- **[config_windows.go](file:///home/ianperd/project/ntfy-client-go/config_windows.go)**: Windows Registry startup entry handling.
- **[notify_linux.go](file:///home/ianperd/project/ntfy-client-go/notify_linux.go)**: Linux D-Bus desktop notification dispatcher with URL action click support.
- **[notify_windows.go](file:///home/ianperd/project/ntfy-client-go/notify_windows.go)**: Windows toast notifications wrapper.
- **[settings_ui_linux.go](file:///home/ianperd/project/ntfy-client-go/settings_ui_linux.go)**: Native Linux GTK-3 settings dialog via Cgo.
- **[settings_ui_windows.go](file:///home/ianperd/project/ntfy-client-go/settings_ui_windows.go)**: Native Win32 settings UI using `lxn/walk`.
- **[sys_linux.go](file:///home/ianperd/project/ntfy-client-go/sys_linux.go)** / **[sys_windows.go](file:///home/ianperd/project/ntfy-client-go/sys_windows.go)**: Platform-specific subprocess isolation and console management.
- **[ntfy.go](file:///home/ianperd/project/ntfy-client-go/ntfy.go)**: Connection handler for HTTP JSON streams (SSE/long-polling) with watchdog and exponential backoff.
- **[icon.png](file:///home/ianperd/project/ntfy-client-go/icon.png)**: App icon asset embedded directly inside the binary.

---

## How to Build from Source

Ensure you have [Go 1.21+](https://go.dev/dl/) installed.

### Automated Installation (Linux)

You can build and install with the automated install script:
```bash
./install.sh
```
This automatically compiles the binary, installs it to `~/.local/bin/ntfy-client`, configures the desktop menu launcher, adds the application icon, and sets up autostart.

To uninstall:
```bash
./uninstall.sh
```

### Manual Build on Linux

Ensure development headers for GTK-3 and pkg-config are installed:

- **Arch Linux / CachyOS:** `sudo pacman -S gtk3 pkgconf gcc`
- **Debian / Ubuntu:** `sudo apt install libgtk-3-dev pkg-config gcc`
- **Fedora:** `sudo dnf install gtk3-devel pkgconf gcc`

Build the binary manually:
```bash
go build -o ntfy-client .
```

### On Windows

1. Install `rsrc` to embed the application manifest:
   ```pwsh
   go install github.com/akavel/rsrc@latest
   ```

2. Generate the resource file:
   ```pwsh
   rsrc -manifest ntfy-client.exe.manifest -o rsrc_windows.syso
   ```

3. Compile the application with GUI mode enabled:
   ```pwsh
   go build -ldflags="-H windowsgui" -o ntfy-client.exe .
   ```

---

## Usage

### Direct Execution
Simply run the compiled executable (`./ntfy-client` on Linux, `ntfy-client.exe` on Windows):
- **First Launch**: Automatically configures autostart (if not already enabled) and notifies user that the client is active in the system tray.
- **System Tray**: Right-click the bell icon to open Settings or exit.
- **Subsequent Runs**: Executing the application while the background daemon is running immediately brings up the native Settings window and exits cleanly.

### CLI Flags
- `-ui-mode`: Opens the native Settings window and exits.
- `-autorun`: Configures the application to run automatically on system startup.
- `-no-autorun`: Removes the application from system startup.

---

## Stopping the Application

1. **Via System Tray (Recommended):**
   - Right-click the bell icon in the notification area / system tray.
   - Choose **Exit**.

2. **Via Terminal:**
   - **Linux:**
     ```bash
     killall ntfy-client
     ```
   - **Windows PowerShell:**
     ```pwsh
     Stop-Process -Name "ntfy-client" -Force
     ```
