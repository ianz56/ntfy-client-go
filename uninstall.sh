#!/usr/bin/env bash
set -euo pipefail

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${BLUE}==>${NC} Uninstalling ntfy-client..."

# 1. Stop any running instance
pkill -f ntfy-client 2>/dev/null || true

# 2. Determine target directories
if [ "$EUID" -eq 0 ]; then
    BIN_PATH="/usr/local/bin/ntfy-client"
    APP_PATH="/usr/share/applications/ntfy-client.desktop"
    ICON_PATH="/usr/share/icons/hicolor/64x64/apps/ntfy-client.png"
else
    BIN_PATH="${HOME}/.local/bin/ntfy-client"
    APP_PATH="${HOME}/.local/share/applications/ntfy-client.desktop"
    ICON_PATH="${HOME}/.local/share/icons/hicolor/64x64/apps/ntfy-client.png"
fi

AUTOSTART_PATH="${HOME}/.config/autostart/ntfy-client.desktop"

# 3. Remove autostart entry
if [ -f "$AUTOSTART_PATH" ]; then
    echo -e "${BLUE}==>${NC} Removing autostart entry..."
    rm -f "$AUTOSTART_PATH"
fi

# 4. Remove desktop entry and icon
if [ -f "$APP_PATH" ]; then
    echo -e "${BLUE}==>${NC} Removing desktop launcher..."
    rm -f "$APP_PATH"
fi

if [ -f "$ICON_PATH" ]; then
    echo -e "${BLUE}==>${NC} Removing application icon..."
    rm -f "$ICON_PATH"
fi

# 5. Remove executable
if [ -f "$BIN_PATH" ]; then
    echo -e "${BLUE}==>${NC} Removing executable..."
    rm -f "$BIN_PATH"
fi

# 6. Update desktop database
if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database "$(dirname "$APP_PATH")" 2>/dev/null || true
fi

echo -e "${GREEN}==> ntfy-client uninstalled successfully!${NC}"

