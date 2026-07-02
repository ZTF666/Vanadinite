#!/bin/bash
set -e

ARGON_INSTALLER_URL="https://download.argon40.com/argon1.sh"

# ── Preflight: argononed ───────────────────────────────────────
echo "→ Checking for argononed daemon..."
if ! systemctl list-units --type=service --all | grep -q "argonone"; then
  echo ""
  echo "  ✗ argononed is not installed."
  echo ""
  read -rp "  Install it now? [Y/n]: " choice
  choice="${choice:-Y}"
  if [[ "$choice" =~ ^[Yy]$ ]]; then
    echo "  → Running Argon40 installer..."
    curl -fsSL "$ARGON_INSTALLER_URL" | bash
    echo "  ✓ argononed installed."
  else
    echo ""
    echo "  Vanadinite requires the argononed daemon to control the fan."
    echo "  Install it manually with:"
    echo ""
    echo "    curl $ARGON_INSTALLER_URL | bash"
    echo ""
    exit 1
  fi
else
  echo "  ✓ argononed found."
fi

# ── Preflight: Go ─────────────────────────────────────────────
echo "→ Checking Go..."
if ! command -v go &>/dev/null; then
  echo "  ✗ Go not found. Install with:"
  echo ""
  echo "    sudo apt install golang -y"
  echo ""
  exit 1
fi
echo "  ✓ Go found."

# ── Preflight: i2c-tools (for fan-speed readout) ──────────────
echo "→ Checking i2c-tools..."
if ! command -v i2cget &>/dev/null; then
  echo "  ⚠ i2cget not found — fan speed readout will show N/A."
  echo "    Install with: sudo apt install i2c-tools -y"
else
  echo "  ✓ i2c-tools found."
fi

# ── Build ─────────────────────────────────────────────────────
echo "→ Building vanadinite..."
go build -o vanadinite .

# ── Install ───────────────────────────────────────────────────
echo "→ Installing to /usr/local/bin/vanadinite..."
sudo cp vanadinite /usr/local/bin/vanadinite
sudo chmod +x /usr/local/bin/vanadinite

echo ""
echo "✓ Done. Run: vanadinite"
