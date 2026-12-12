#!/bin/bash

set -e

cd "$(dirname "$0")"

ARCH="$(uname -m)"

# Detect Apple Silicon even when running under Rosetta.
if [ "$(sysctl -n hw.optional.arm64 2>/dev/null)" = "1" ]; then
    ARCH="arm64"
fi

case "$ARCH" in
    arm64)
        BIN="gigachat-darwin-arm64"
        ;;

    x86_64)
        BIN="gigachat-darwin-amd64"
        ;;

    *)
        echo "[ERROR] Unsupported architecture: $ARCH"
        exit 1
        ;;
esac

if [ ! -f "$BIN" ]; then
    echo "[ERROR] Executable not found: $BIN"
    exit 1
fi

if [ ! -x "$BIN" ]; then
    chmod +x "$BIN"
fi

exec "$PWD/$BIN" \
    -config "$PWD/config.json" \
    "$@"
