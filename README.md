# Windows ntfy Client (Go, Native Toast, System Tray)

A lightweight, portable, and standalone Windows client (`ntfy-client.exe`) for [ntfy.sh](https://ntfy.sh) written in Go. It listens to messages from a `ntfy` server in real-time, displays them as native Windows Toast Notifications, and runs silently in the background with a System Tray icon.

---

## Features

- 🔔 **Native Windows Toasts:** Clean Windows 10/11 system notifications built using the `go-toast/toast` library.
- ⚙️ **System Tray Integration:** Runs silently in the background with a tray icon (no black CMD console window pop-ups). Right-click to see the current topic or click **Exit**.
- 🚀 **Auto Run on Boot:** Automatically registers the selected topic & server to the Windows Startup Registry (`HKCU\Software\Microsoft\Windows\CurrentVersion\Run`).
- 🌐 **Self-Host Support:** Works seamlessly with the public `ntfy.sh` server or custom *self-hosted* instances.
- 📦 **Zero CGO:** Built purely in Go with no dependency on external C compilers.

---

## Project Structure

- **[main.go](file:///D:/Project/ntfy-client-go/main.go)**: Entry point, command line flag parsing, tray initializing, and concurrency routine management.
- **[ntfy.go](file:///D:/Project/ntfy-client-go/ntfy.go)**: Connection handler for HTTP JSON streams (SSE/long-polling) from the ntfy server.
- **[notify.go](file:///D:/Project/ntfy-client-go/notify.go)**: Wrapper for triggering Windows Native Toast Notifications.
- **[config.go](file:///D:/Project/ntfy-client-go/config.go)**: Methods to handle Windows Registry Startup entries.
- **[icon.png](file:///D:/Project/ntfy-client-go/icon.png)**: App icon asset embedded directly inside the binary during compilation.

---

## How to Build from Source

Ensure you have [Go 1.16+](https://go.dev/dl/) installed.

1. Open PowerShell or Command Prompt in the project folder.
2. Run the compiler command:
   ```pwsh
   $env:GOOS="windows"
   $env:GOARCH="amd64"
   go build -ldflags "-H=windowsgui" -o ntfy-client.exe
   ```
   *Note: The `-ldflags "-H=windowsgui"` flag prevents the console window from appearing when the application runs.*

---

## CLI Usage

### 1. Direct Execution
Run the client by specifying your target topic and custom server (optional):
```pwsh
.\ntfy-client.exe -topic my-topic
```
Or for a self-hosted server:
```pwsh
.\ntfy-client.exe -topic my-topic -server https://ntfy.yourdomain.com
```

### 2. Setting up Auto Run on Boot (Startup Setup)
To register the application so it automatically starts in the background when Windows boots up:
```pwsh
.\ntfy-client.exe -topic my-topic -server https://ntfy.yourdomain.com -autorun
```
*This command creates a key inside the Windows Registry CurrentUser Run subkey with your specific configuration arguments.*

### 3. Disabling Auto Run
To remove the application from Windows Startup registry:
```pwsh
.\ntfy-client.exe -no-autorun
```

---

## Stopping the Application

1. **Via System Tray (Recommended):**
   - Click the bell icon in the notification area (system tray at the bottom right corner of the screen).
   - Right-click and choose **Exit**.
   
2. **Via PowerShell/CMD (Force Kill):**
   ```pwsh
   Stop-Process -Name "ntfy-client" -Force
   ```
