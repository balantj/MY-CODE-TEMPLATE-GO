#!/bin/bash

# Define project name
PROJECT_NAME="gut-app"
DIST_DIR="dist"

echo "--- Starting Build Process for $PROJECT_NAME ---"

# 1. Initialize Module if not exists
if [ ! -f "go.mod" ]; then
    echo "Initializing Go module..."
    go mod init gut
fi

# 2. Fetch Dependencies
echo "Fetching dependencies..."
go get github.com/shirou/gopsutil/v3
go get gopkg.in/ini.v1
go get modernc.org/sqlite
go mod tidy

# 3. Prepare Output Directory
if [ -d "$DIST_DIR" ]; then
    rm -rf "$DIST_DIR"
fi
mkdir -p "$DIST_DIR"

# 4. Cross-Compilation Function
build_target() {
    local os=$1
    local arch=$2
    local ext=$3
    
    echo "Building for $os/$arch..."
    
    # CGO_ENABLED=0 is crucial for static binaries, especially with modernc.org/sqlite
    # -s -w strips debug information to reduce binary size
    env CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build \
        -ldflags="-s -w" \
        -o "$DIST_DIR/${PROJECT_NAME}-${os}-${arch}${ext}" \
        src/main.go
        
    if [ $? -eq 0 ]; then
        echo "✓ Success: $DIST_DIR/${PROJECT_NAME}-${os}-${arch}${ext}"
    else
        echo "✗ Error: Failed to build for $os/$arch"
    fi
}

# 5. Execute Builds
build_target "linux"   "amd64" ""
build_target "windows" "amd64" ".exe"
build_target "darwin"  "amd64" ""
build_target "darwin"  "arm64" ""

echo "--- Build Process Complete ---"
echo "Binaries are located in the '$DIST_DIR' directory."