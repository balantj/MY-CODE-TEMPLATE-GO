#!/bin/bash

set -e # Exit on any error

PROJECT_NAME="gut-app"
# Get the absolute path to the project root
WORK_DIR="$(cd "$(dirname "$0")" && pwd)"
DIST_DIR="${WORK_DIR}/dist"
SRC_DIR="${WORK_DIR}/src"

echo "========================================================================================================================"
echo "Starting Build Process for $PROJECT_NAME "
echo "========================================================================================================================"

### 1. Ensure we are in the source directory where go.mod lives
cd "$SRC_DIR"

### 2. Initialize Module if not exists
if [ ! -f "go.mod" ]; then
    echo "Initializing Go module..."
    go mod init gut
fi

### 3. Fetch Dependencies
echo "Fetching dependencies..."
go mod tidy -v # -v here shows which modules are being downloaded

### 4. Prepare Output Directory
echo "Cleaning dist directory..."
rm -rf "$DIST_DIR"
mkdir -p "$DIST_DIR"


### 5. Cross-Compilation Function
build_target() {
    local os=$1
    local arch=$2
    local ext=$3
    local output_path="${DIST_DIR}/${PROJECT_NAME}-${os}-${arch}${ext}"

    echo "------------------------------------------------------------------------------------------------------------------------"
    echo "🔨 Building for $os/$arch..."

  
    ### Added -x to show exactly what the compiler is doing (verbose mode) "go build -x -v \"
    env CGO_ENABLED=0 GOOS=$os GOARCH=$arch \
        go build \
        -ldflags="-s -w" \
        -o "$output_path" \
        . 
        #> /dev/null 2>&1

    if [ $? -eq 0 ]; then
        echo "✅ Success: $output_path"
    else
        echo "❌ Error: Failed to build for $os/$arch"
        return 1
    fi
}

### 6. Execute Builds
build_target "linux"   "amd64" ""
build_target "windows" "amd64" ".exe"
build_target "darwin"  "arm64" ""

echo "========================================================================================================================"
echo "   Build Process Complete"
echo "========================================================================================================================"
echo "Binaries are located in: $DIST_DIR"

