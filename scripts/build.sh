#!/bin/bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "$ROOT"

VERSION="${1:-0.9.0}"
DIST="$ROOT/dist"
FINAL="$DIST/v$VERSION"

if [[ ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "[ERROR] Invalid version: $VERSION"
    exit 1
fi

mkdir -p "$DIST"

if [ -e "$FINAL" ]; then
    echo "[ERROR] Release already exists: $FINAL"
    echo "Use a new version or move the old build."
    exit 1
fi

WORK="$(mktemp -d "$DIST/.build.XXXXXX")"

trap 'rm -rf "$WORK"' EXIT

OUT="$WORK/output"

USB_NAME="GIGA-Portable-v${VERSION}-USB"
USB_DIR="$WORK/$USB_NAME"

mkdir -p "$USB_DIR" "$OUT"

echo "========================================"
echo " GIGA Portable Build System"
echo " Version: $VERSION"
echo "========================================"

echo
echo "[1/5] Checking dependencies..."

go mod verify

echo
echo "[2/5] Running checks and tests..."

go vet -mod=readonly ./...
go test -mod=readonly ./...

build() {
    local target_os="$1"
    local target_arch="$2"
    local filename="$3"

    echo
    echo "[BUILD] $target_os/$target_arch"

    GOOS="$target_os" \
    GOARCH="$target_arch" \
    CGO_ENABLED=0 \
    go build \
        -mod=readonly \
        -trimpath \
        -ldflags="-s -w -X main.version=$VERSION" \
        -o "$USB_DIR/$filename" \
        .

    echo "[OK] $filename"
}

echo
echo "[3/5] Building executables..."

build windows amd64 gigachat-windows-amd64.exe
build windows arm64 gigachat-windows-arm64.exe
build darwin amd64 gigachat-darwin-amd64
build darwin arm64 gigachat-darwin-arm64

echo
echo "[4/5] Packaging..."

cp packaging/README.txt "$USB_DIR/"
cp config.example.json "$USB_DIR/"

cp packaging/Start-macOS.command "$USB_DIR/"

# Convert the Windows launcher to CRLF.
awk '{ sub(/\r$/, ""); printf "%s\r\n", $0 }' \
    packaging/Start-Windows.cmd \
    > "$USB_DIR/Start-Windows.cmd"

chmod +x "$USB_DIR/Start-macOS.command"
chmod +x "$USB_DIR/gigachat-darwin-amd64"
chmod +x "$USB_DIR/gigachat-darwin-arm64"

if [ -f LICENSE ]; then
    cp LICENSE "$USB_DIR/"
fi

if [ -f THIRD_PARTY_NOTICES.txt ]; then
    cp THIRD_PARTY_NOTICES.txt "$USB_DIR/"
fi

archive() {
    local name="$1"

    (
        cd "$WORK"

        zip -q -X -r \
            "$OUT/$name.zip" \
            "$name"
    )

    echo "[ZIP] $name.zip"
}

package_single() {
    local platform="$1"
    local binary="$2"
    local launcher="$3"

    local name="GIGA-Portable-v${VERSION}-${platform}"
    local directory="$WORK/$name"

    mkdir -p "$directory"

    cp "$USB_DIR/$binary" "$directory/"
    cp "$USB_DIR/$launcher" "$directory/"
    cp "$USB_DIR/README.txt" "$directory/"
    cp "$USB_DIR/config.example.json" "$directory/"

    if [ -f "$USB_DIR/LICENSE" ]; then
        cp "$USB_DIR/LICENSE" "$directory/"
    fi

    if [ -f "$USB_DIR/THIRD_PARTY_NOTICES.txt" ]; then
        cp "$USB_DIR/THIRD_PARTY_NOTICES.txt" "$directory/"
    fi

    archive "$name"
}

package_single \
    Windows-x64 \
    gigachat-windows-amd64.exe \
    Start-Windows.cmd

package_single \
    Windows-ARM64 \
    gigachat-windows-arm64.exe \
    Start-Windows.cmd

package_single \
    macOS-Intel \
    gigachat-darwin-amd64 \
    Start-macOS.command

package_single \
    macOS-AppleSilicon \
    gigachat-darwin-arm64 \
    Start-macOS.command

archive "$USB_NAME"

echo
echo "[5/5] Generating SHA-256 checksums..."

(
    cd "$OUT"

    shasum -a 256 ./*.zip > SHA256SUMS.txt

    shasum -a 256 -c SHA256SUMS.txt
)

mv "$OUT" "$FINAL"

echo
echo "========================================"
echo " BUILD COMPLETED SUCCESSFULLY"
echo "========================================"
echo
echo "Release directory:"
echo "$FINAL"
echo

ls -lh "$FINAL"
