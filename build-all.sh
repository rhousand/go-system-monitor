#!/bin/bash

# build-all.sh - Build binaries for multiple platforms

set -e  # Exit on error

OUTPUT_DIR="./bin"
APP_NAME="system-monitor"

echo "🏗️  Building Go System Monitor for multiple platforms..."
echo ""

# Create output directory
mkdir -p "$OUTPUT_DIR"

# Function to build with error handling
build_platform() {
    local GOOS=$1
    local GOARCH=$2
    local OUTPUT=$3
    local CC=$4
    local LDFLAGS=$5

    if [ -n "$CC" ]; then
        # CGO build with custom C compiler
        if [ -n "$LDFLAGS" ]; then
            CGO_ENABLED=1 CC="$CC" CGO_LDFLAGS="$LDFLAGS" GOOS="$GOOS" GOARCH="$GOARCH" \
                go build -ldflags '-linkmode external -extldflags "-static"' -o "$OUTPUT" main.go
        else
            CGO_ENABLED=1 CC="$CC" GOOS="$GOOS" GOARCH="$GOARCH" \
                go build -o "$OUTPUT" main.go
        fi
    else
        # Native build
        CGO_ENABLED=1 GOOS="$GOOS" GOARCH="$GOARCH" \
            go build -o "$OUTPUT" main.go
    fi
}

# 1. Build macOS (native - always works)
echo "✅ Building macOS binary..."
build_platform "darwin" "amd64" "$OUTPUT_DIR/$APP_NAME-mac" ""
echo "   ✓ Created: $OUTPUT_DIR/$APP_NAME-mac"
echo ""

# 2. Build Linux (requires musl-cross or zig cc)
echo "🐧 Building Linux binary (static)..."
if command -v x86_64-linux-musl-gcc &> /dev/null; then
    # musl-cross is available - build static binary
    build_platform "linux" "amd64" "$OUTPUT_DIR/$APP_NAME-linux-amd64" "x86_64-linux-musl-gcc" "-static"
    echo "   ✓ Created: $OUTPUT_DIR/$APP_NAME-linux-amd64 (static)"
elif command -v zig &> /dev/null; then
    # Zig can act as C cross-compiler
    build_platform "linux" "amd64" "$OUTPUT_DIR/$APP_NAME-linux-amd64" "zig cc -target x86_64-linux-musl" "-static"
    echo "   ✓ Created: $OUTPUT_DIR/$APP_NAME-linux-amd64 (static)"
else
    echo "   ⚠️  Skipped: Linux cross-compilation tools not found"
    echo "   Install with: brew install FiloSottile/musl-cross/musl-cross"
    echo "   Or use Docker build (requires Docker Desktop running)"
fi
echo ""

# 3. Build Windows (requires mingw-w64)
echo "🪟  Building Windows binary..."
if command -v x86_64-w64-mingw32-gcc &> /dev/null; then
    # mingw-w64 is available
    build_platform "windows" "amd64" "$OUTPUT_DIR/$APP_NAME-windows.exe" "x86_64-w64-mingw32-gcc"
    echo "   ✓ Created: $OUTPUT_DIR/$APP_NAME-windows.exe"
else
    echo "   ⚠️  Skipped: Windows cross-compilation tools not found"
    echo "   Install with: brew install mingw-w64"
fi
echo ""

# Summary
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📦 Build Summary:"
ls -lh "$OUTPUT_DIR"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
