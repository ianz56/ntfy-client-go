# ntfy-client-go Development Guidelines & Guardrails

## 1. Process Architecture & Subprocess Isolation
- **Single-Instance Enforcement:**
  The daemon binds to TCP `127.0.0.1:48992` as a process lock. If the port is busy, secondary invocations must delegate to the GUI settings subprocess (`-ui-mode`) and terminate cleanly.
- **Standalone GUI Subprocess:**
  Do not run the Win32 `walk` GUI event loop inside the primary daemon goroutines. Launch the settings dialog via an isolated subprocess (`exec.Command(exePath, "-ui-mode")`) with `CreationFlags: 0x08000000` (`CREATE_NO_WINDOW`) to avoid deadlocks with the system tray.
- **Environment Inheritance:**
  Always propagate `os.Environ()` to launched child processes so `%APPDATA%` is preserved for consistent configuration resolution.

## 2. Windows Subsystem, Console & Manifest
- **Console Handling:**
  Always call `FreeConsole()` (via `kernel32.dll`) on startup for GUI/daemon modes to prevent stuck consoles and guard against unexpected termination from console close events.
- **Compilation & Manifests:**
  Build for production using `go build -ldflags="-H windowsgui" -o ntfy-client.exe .`.
  Modern visual styles and DPI scaling require embedding `ntfy-client.exe.manifest` via `rsrc -manifest ntfy-client.exe.manifest -o rsrc_windows.syso` prior to compilation.

## 3. UI Development (`lxn/walk`)
- **Event Handler Suppression:**
  When programmatically setting widget state during window initialization (e.g. `SetChecked` on check boxes), guard the event callbacks using suppression booleans to prevent recursive or premature change triggers.
- **Atomic Config Persistence:**
  Save configurations safely. The daemon monitors `config.json` modtime via `watchConfig()` and hot-reloads subscription goroutines without requiring a daemon restart. Never wipe configuration files on parse errors.

## 4. Resilient Network & SSE Subscriptions
- **Watchdog Timer:**
  HTTP streaming connections must enforce an idle watchdog timer (75 seconds, matching ntfy's 45s keepalive). Force-close `resp.Body` upon expiration to unblock hung reader goroutines.
- **Reconnection & Backoff:**
  Manage reconnection loops using exponential backoff (1s to 120s max). Only reset the backoff counter if a connection has remained healthy for >15 seconds.
- **Graceful Context Cancellation:**
  Ensure all subscription worker goroutines listen to `runCtx.Done()` and exit immediately without leaking threads.
