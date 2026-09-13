#!/usr/bin/env bash
set -euo pipefail

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${BLUE}==>${NC} Installing ntfy-client..."

# 1. Check prerequisites
for cmd in go gcc pkg-config; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
        echo -e "${RED}Error:${NC} Required command '$cmd' is not installed."
        exit 1
    fi
done

if ! pkg-config --exists gtk+-3.0; then
    echo -e "${RED}Error:${NC} GTK-3 development headers not found (pkg-config gtk+-3.0 failed)."
    echo "Please install gtk3 development packages:"
    echo "  Arch/CachyOS: sudo pacman -S gtk3"
    echo "  Debian/Ubuntu: sudo apt install libgtk-3-dev"
    echo "  Fedora:        sudo dnf install gtk3-devel"
    exit 1
fi

# 2. Compile binary
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

echo -e "${BLUE}==>${NC} Compiling binary..."
go build -o ntfy-client .

# 3. Determine destination directories
if [ "$EUID" -eq 0 ]; then
    BIN_DIR="/usr/local/bin"
    APP_DIR="/usr/share/applications"
    ICON_DIR="/usr/share/icons/hicolor/64x64/apps"
else
    BIN_DIR="${HOME}/.local/bin"
    APP_DIR="${HOME}/.local/share/applications"
    ICON_DIR="${HOME}/.local/share/icons/hicolor/64x64/apps"
fi

mkdir -p "$BIN_DIR" "$APP_DIR" "$ICON_DIR"

# 4. Copy binary and assets
echo -e "${BLUE}==>${NC} Installing executable to ${BIN_DIR}/ntfy-client..."
install -m 755 ntfy-client "${BIN_DIR}/ntfy-client"

if [ -f "icon.png" ]; then
    echo -e "${BLUE}==>${NC} Installing application icon..."
    install -m 644 icon.png "${ICON_DIR}/ntfy-client.png"
fi

# 5. Create Desktop Entry
echo -e "${BLUE}==>${NC} Creating application menu launcher..."
cat << EOF > "${APP_DIR}/ntfy-client.desktop"
[Desktop Entry]
Type=Application
Version=1.0
Name=ntfy Client
Comment=Desktop client for ntfy.sh with notifications and system tray
Exec=${BIN_DIR}/ntfy-client
Icon=ntfy-client
Terminal=false
Categories=Utility;Network;
EOF

chmod 644 "${APP_DIR}/ntfy-client.desktop"

# 6. Update system desktop/icon caches if available
if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database "$APP_DIR" 2>/dev/null || true
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
    gtk-update-icon-cache -f -t "$(dirname "$(dirname "$ICON_DIR")")" 2>/dev/null || true
fi

# 7. Configure Autostart
echo -e "${BLUE}==>${NC} Registering autostart on system login..."
"${BIN_DIR}/ntfy-client" -autorun

echo ""
echo -e "${GREEN}==> Installation completed successfully!${NC}"
echo -e "Executable installed at:  ${GREEN}${BIN_DIR}/ntfy-client${NC}"
echo -e "Desktop entry created at: ${GREEN}${APP_DIR}/ntfy-client.desktop${NC}"
echo ""
echo "To run ntfy-client now, execute:"
echo -e "  ${YELLOW}ntfy-client &${NC}"
echo ""
echo "To open settings directly:"
echo -e "  ${YELLOW}ntfy-client -ui-mode${NC}"

