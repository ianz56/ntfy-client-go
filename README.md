# Windows ntfy Client (Go, Native Win32 GUI, System Tray)

A lightweight, portable, and standalone Windows client (`ntfy-client.exe`) for [ntfy.sh](https://ntfy.sh) written in Go. It listens to messages from a `ntfy` server in real-time, displays them as native Windows Toast Notifications, and runs silently in the background with a System Tray icon. 

It features a native Win32 GUI settings panel (powered by `lxn/walk`) to easily add, manage multiple subscriptions, and toggle Startup settings.

---

## Features

- 🔔 **Native Windows Toasts:** Clean Windows 10/11 system notifications built using the `go-toast/toast` library.
- 🎨 **Native Win32 GUI Settings:** A fast, native Windows dialog box to manage subscription lists. No HTML or webview components required.
- ⚙️ **System Tray Integration:** Runs silently in the background with a tray icon. Double-clicking the app launches settings directly, or right-click to open settings or exit.
- 🚀 **Auto Run on Boot:** Automatically registers the application to the Windows Startup Registry (`HKCU\Software\Microsoft\Windows\CurrentVersion\Run`).
- 🌐 **Self-Host Support:** Works seamlessly with the public `ntfy.sh` server or custom *self-hosted* instances.
- 🔒 **Single Instance Lock:** Prevents multiple running background processes by listening to a single loopback port.

---

## Project Structure

- **[main.go](file:///D:/Project/ntfy-client-go/main.go)**: Entry point, process lock, tray initialization, system tray run loop, configuration saving logic, and background subscription polling.
- **[settings_ui.go](file:///D:/Project/ntfy-client-go/settings_ui.go)**: Native Win32 settings UI using `lxn/walk` implementing standard `walk.TableModel` for the subscription table.
- **[ntfy.go](file:///D:/Project/ntfy-client-go/ntfy.go)**: Connection handler for HTTP JSON streams (SSE/long-polling) from the ntfy server.
- **[notify.go](file:///D:/Project/ntfy-client-go/notify.go)**: Wrapper for triggering Windows Native Toast Notifications.
- **[config.go](file:///D:/Project/ntfy-client-go/config.go)**: Methods to handle Windows Registry Startup entries.
- **[ntfy-client.exe.manifest](file:///D:/Project/ntfy-client-go/ntfy-client.exe.manifest)**: Windows Application Manifest for enabling modern Common Controls 6.0 (visual styles) and DPI awareness.
- **[icon.png](file:///D:/Project/ntfy-client-go/icon.png)**: App icon asset embedded directly inside the binary.

---

## How to Build from Source

Ensure you have [Go 1.21+](https://go.dev/dl/) installed.

1. Install `rsrc` to embed the application manifest:
   ```pwsh
   go install github.com/akavel/rsrc@latest
   ```

2. Generate the resource file:
   ```pwsh
   rsrc -manifest ntfy-client.exe.manifest -o rsrc_windows.syso
   ```

3. Compile the application with GUI mode enabled to suppress the console window:
   ```pwsh
   go build -ldflags="-H windowsgui" -o ntfy-client.exe .
   ```

---

## Usage

### Direct Execution
Simply run the compiled executable (`ntfy-client.exe`) via Windows Explorer or Command Line. 
- **First Launch**: A settings window will appear to let you enter topics. Once configured, click **Save & Apply**.
- **System Tray**: Right-click the bell icon in the bottom-right tray to open Settings or exit.
- **Subsequent Runs**: Double-clicking the `.exe` will launch the Settings window directly if the background process is already running.

### CLI Flags
- `-ui-mode`: Forces the Settings window to open immediately.
- `-autorun`: Installs the application to startup directly.
- `-no-autorun`: Removes the application from Windows Startup registry.

---

## Stopping the Application

1. **Via System Tray (Recommended):**
   - Click the bell icon in the notification area (system tray at the bottom right corner of the screen).
   - Right-click and choose **Exit**.
   
2. **Via PowerShell (Force Kill):**
   ```pwsh
   Stop-Process -Name "ntfy-client" -Force
   ```

