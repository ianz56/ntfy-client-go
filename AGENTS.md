# ntfy-client-go Development Guidelines & Guardrails

## 1. Process Architecture & Subprocess Isolation
- **Single-Instance Enforcement:**
  The daemon binds to TCP `127.0.0.1:48992` as a process lock. If the port is busy, secondary invocations must delegate to the GUI settings subprocess (`-ui-mode`) and terminate cleanly.
- **Standalone GUI Subprocess:**
  Do not run GUI event loops (Win32 `walk` or Linux GTK) inside the primary daemon goroutines. Launch the settings dialog via an isolated subprocess (`exec.Command(exePath, "-ui-mode")`):
  - On Windows: use `SysProcAttr` with `CreationFlags: 0x08000000` (`CREATE_NO_WINDOW`) to avoid deadlocks with the system tray.
  - On Linux: use `SysProcAttr` with `Setsid: true` to detach cleanly from the calling terminal/session.
- **Environment Inheritance:**
  Always propagate `os.Environ()` to launched child processes so `%APPDATA%` (Windows) and `$XDG_CONFIG_HOME`/`$HOME` (Linux) are preserved for consistent configuration resolution.

## 2. Platform Subsystems & Manifests
- **Console Handling:**
  On Windows, call `FreeConsole()` (via `kernel32.dll`) on startup for GUI/daemon modes to prevent stuck consoles and guard against unexpected termination from console close events. On Linux, console hiding is a no-op.
- **Compilation & Manifests:**
  - Linux: Build with standard `go build -o ntfy-client .` (requires `gtk+-3.0` headers and `pkg-config`).
  - Windows: Modern visual styles and DPI scaling require embedding `ntfy-client.exe.manifest` via `rsrc -manifest ntfy-client.exe.manifest -o rsrc_windows.syso` prior to `go build -ldflags="-H windowsgui" -o ntfy-client.exe .`.

## 3. UI Development (GTK-3 on Linux, lxn/walk on Windows)
- **Native Widgets Only (No Webviews):**
  The user interface must strictly use native UI widgets (GTK-3 on Linux, Win32 Common Controls via `walk` on Windows). Never introduce HTML, WebViews, Electron, or browser runtimes.
- **Event Handler Suppression:**
  When programmatically setting widget state during window initialization (e.g. `SetChecked` on check boxes), guard the event callbacks using suppression flags to prevent recursive or premature change triggers.
- **Atomic Config Persistence:**
  Save configurations safely. The daemon monitors `config.json` modtime via `watchConfig()` and hot-reloads subscription goroutines without requiring a daemon restart. Never wipe configuration files on parse errors.

## 4. Resilient Network & SSE Subscriptions
- **Watchdog Timer:**
  HTTP streaming connections must enforce an idle watchdog timer (75 seconds, matching ntfy's 45s keepalive). Force-close `resp.Body` upon expiration to unblock hung reader goroutines.
- **Reconnection & Backoff:**
  Manage reconnection loops using exponential backoff (1s to 120s max). Only reset the backoff counter if a connection has remained healthy for >15 seconds.
- **Graceful Context Cancellation:**
  Ensure all subscription worker goroutines listen to `runCtx.Done()` and exit immediately without leaking threads.
