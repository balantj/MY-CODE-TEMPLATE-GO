# GUT - Go Universal Template

GUT is a cross-platform template for creating standalone Go applications. It includes modules for system discovery, a web server, and database initialization, providing a solid foundation for a variety of projects.

## Features

- **Cross-Platform:** Builds for Windows, Linux, and macOS out of the box.
- **System Discovery:** Logs basic information about the host system (OS, user, CPU, memory, disk).
- **Web Server:** A simple HTTP server using the standard library.
- **Database:** Initializes a SQLite database for configuration or application state.
- **Configuration:** Manages configuration through an external `.ini` file.
- **Self-Contained:** Designed to run without external dependencies once built.

## Project Structure

The project is organized into the following directories:

- **`src`**: Contains the Go source code for the application.
- **`dist`**: Contains the compiled binaries after running the build script.

## Building

The project includes build scripts for both Bash (Linux/macOS) and PowerShell (Windows). The scripts will handle dependency fetching, compiling, and packaging the binaries into the `dist` directory.

**On Linux or macOS:**
```bash
./build.sh
```

**On Windows (PowerShell):**
```powershell
.\build.ps1
```
> If you encounter an error about script execution being disabled, you may need to adjust the execution policy for your current session by running this command first:
> `Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope Process`

## Running

After building, the executables will be located in the `dist` directory.

- On Windows: `dist\gut-app-windows-amd64.exe`
- On Linux: `./dist/gut-app-linux-amd64`
- On macOS (Intel): `./dist/gut-app-darwin-amd64`
- On macOS (Apple Silicon): `./dist/gut-app-darwin-arm64`

When you run the application for the first time, it will automatically create a `config.ini` and `data.db` file in the same directory as the executable.

## Configuration

Configuration is handled by the `config.ini` file.

```ini
[server]
port     = 8080 ; The port for the HTTP server
use_tls  = false; Set to true to enable HTTPS
cert_file =     ; Path to your SSL certificate file
key_file  =     ; Path to your SSL key file

[database]
path = data.db ; Path to the SQLite database file
```

## Command-Line Flags

You can use the following flags when running the application:

| Flag        | Alias | Description                  |
|-------------|-------|------------------------------|
| `--help`    | `-h`  | Show the help message.       |
| `--cfg`     | `-c`  | Path to the `config.ini` file. |

**Example:**
```
./dist/gut-app-linux-amd64 -c /etc/gut/config.ini
```
