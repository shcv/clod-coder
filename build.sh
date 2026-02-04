#!/bin/sh
# Build script for claude-coder and cool-retro-term
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

info() { printf "${GREEN}[*]${NC} %s\n" "$1"; }
warn() { printf "${YELLOW}[!]${NC} %s\n" "$1"; }
err()  { printf "${RED}[!]${NC} %s\n" "$1"; }

# Parse args
BUILD_CRT=true
BUILD_GAME=true
INSTALL_DIR=""

while [ $# -gt 0 ]; do
  case "$1" in
    --game-only) BUILD_CRT=false; shift ;;
    --crt-only)  BUILD_GAME=false; shift ;;
    --install)   INSTALL_DIR="$2"; shift 2 ;;
    --help|-h)
      echo "Usage: $0 [options]"
      echo "  --game-only    Only build claude-coder"
      echo "  --crt-only     Only build cool-retro-term"
      echo "  --install DIR  Copy binaries to DIR"
      echo "  --help         Show this help"
      exit 0
      ;;
    *) err "Unknown option: $1"; exit 1 ;;
  esac
done

# Initialize/update submodules
info "Updating git submodules..."
git submodule update --init --recursive

# Build cool-retro-term
if [ "$BUILD_CRT" = true ]; then
  info "Building cool-retro-term..."
  if ! command -v qmake >/dev/null 2>&1; then
    err "qmake not found. Install Qt5 dev packages:"
    err "  Debian/Ubuntu: apt install qtbase5-dev qtdeclarative5-dev qml-module-qtquick-controls qml-module-qtgraphicaleffects"
    err "  Guix: guix install qtbase qtdeclarative"
    exit 1
  fi
  cd cool-retro-term
  qmake
  make -j"$(nproc 2>/dev/null || echo 2)"
  cd "$SCRIPT_DIR"
  info "cool-retro-term built successfully"
fi

# Build claude-coder
if [ "$BUILD_GAME" = true ]; then
  info "Building claude-coder..."
  if ! command -v go >/dev/null 2>&1; then
    err "Go not found. Install Go 1.21+."
    exit 1
  fi
  go build -o claude-coder ./cmd/claude-coder/
  info "claude-coder built successfully"
fi

# Optional install
if [ -n "$INSTALL_DIR" ]; then
  info "Installing to $INSTALL_DIR..."
  mkdir -p "$INSTALL_DIR"
  if [ "$BUILD_GAME" = true ]; then
    cp claude-coder "$INSTALL_DIR/"
    cp hooks/claude-coder-hook.sh "$INSTALL_DIR/"
    chmod +x "$INSTALL_DIR/claude-coder-hook.sh"
  fi
  if [ "$BUILD_CRT" = true ] && [ -f cool-retro-term/cool-retro-term ]; then
    cp cool-retro-term/cool-retro-term "$INSTALL_DIR/"
  fi
  info "Installed to $INSTALL_DIR"
fi

info "Done."
