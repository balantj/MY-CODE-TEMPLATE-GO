# Define project name
$ProjectName = "gut-app"
$DistDir = "dist"

Write-Host "--- Starting Build Process for $ProjectName ---"

# 1. Initialize Module if not exists
if (-not (Test-Path "go.mod")) {
    Write-Host "Initializing Go module..."
    go mod init gut
}

# 2. Fetch Dependencies
Write-Host "Fetching dependencies..."
go get github.com/shirou/gopsutil/v3
go get gopkg.in/ini.v1
go get modernc.org/sqlite
go mod tidy

# 3. Prepare Output Directory
if (Test-Path $DistDir) {
    Remove-Item -Recurse -Force $DistDir
}
New-Item -ItemType Directory -Path $DistDir

# 4. Cross-Compilation Function
function Build-Target {
    param (
        [string]$OS,
        [string]$Arch,
        [string]$Ext
    )
    
    Write-Host "Building for $OS/$Arch..."
    
    # CGO_ENABLED=0 is crucial for static binaries, especially with modernc.org/sqlite
    # -s -w strips debug information to reduce binary size
    $env:CGO_ENABLED = "0"
    $env:GOOS = $OS
    $env:GOARCH = $Arch
    
    go build -ldflags="-s -w" -o "$DistDir/${ProjectName}-${OS}-${Arch}${Ext}" src/main.go
        
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✓ Success: $DistDir/${ProjectName}-${OS}-${Arch}${Ext}"
    } else {
        Write-Host "✗ Failed to build for $OS/$Arch"
    }
}

# 5. Execute Builds
Build-Target "linux"   "amd64" ""
Build-Target "windows" "amd64" ".exe"
Build-Target "darwin"  "amd64" ""
Build-Target "darwin"  "arm64" ""

Write-Host "--- Build Process Complete ---"
Write-Host "Binaries are located in the '$DistDir' directory."
