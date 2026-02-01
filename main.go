package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"runtime"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"gopkg.in/ini.v1"
	_ "modernc.org/sqlite" // Pure Go SQLite driver
)

// Config holds the application configuration
type Config struct {
	Server struct {
		Port     int    `ini:"port"`
		UseTLS   bool   `ini:"use_tls"`
		CertFile string `ini:"cert_file"`
		KeyFile  string `ini:"key_file"`
	} `ini:"server"`
	Database struct {
		Path string `ini:"path"`
	} `ini:"database"`
}

var (
	configPath string
	showHelp   bool
)

func init() {
	flag.StringVar(&configPath, "c", "", "Path to config.ini file")
	flag.StringVar(&configPath, "cfg", "", "Path to config.ini file")
	flag.BoolVar(&showHelp, "h", false, "Show help message")
	flag.BoolVar(&showHelp, "help", false, "Show help message")
}

func main() {
	flag.Parse()

	if showHelp {
		fmt.Println("GUT - Go Universal Template")
		fmt.Println("A template for Go applications with system discovery, server, and database modules.")
		fmt.Println("\nUsage:")
		flag.PrintDefaults()
		return
	}

	// 1. Load Configuration
	cfg := loadConfig(configPath)

	// 2. System Discovery Module
	log.Println("--- System Discovery ---")
	if err := logSystemInfo(); err != nil {
		log.Printf("Error gathering system info: %v", err)
	}

	// 3. Initialize SQLite Database (Advanced Config/State)
	log.Println("--- Database Initialization ---")
	if err := initDB(cfg.Database.Path); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 4. Start Server Module
	log.Printf("--- Starting Server on port %d ---", cfg.Server.Port)
	startServer(cfg)
}

func loadConfig(path string) *Config {
	cfg := &Config{}
	// Set defaults
	cfg.Server.Port = 8080
	cfg.Server.UseTLS = false
	dbPath := "./data.db"

	// Determine config file path
	if path == "" {
		exe, err := os.Executable()
		if err != nil {
			log.Fatalf("Failed to get executable path: %v", err)
		}
		path = filepath.Join(filepath.Dir(exe), "config.ini")
		dbPath = filepath.Join(filepath.Dir(exe), "data.db")
	}
	cfg.Database.Path = dbPath

	// Attempt to load from file
	iniFile, err := ini.Load(path)
	if err != nil {
		log.Printf("Config file not found or invalid (%s). Creating a new one with default values.", path)
		
		// Create a new file with default configuration
		iniFile = ini.Empty()
		if err := ini.ReflectFrom(iniFile, cfg); err != nil {
			log.Fatalf("Failed to reflect default config: %v", err)
		}
		if err := iniFile.SaveTo(path); err != nil {
			log.Fatalf("Failed to save default config file: %v", err)
		}
		log.Printf("Successfully created default config at %s", path)
		return cfg
	}

	if err := iniFile.MapTo(cfg); err != nil {
		log.Printf("Error mapping config: %v, using defaults", err)
	}
	return cfg
}

func logSystemInfo() error {
	// Identity
	currentUser, err := user.Current()
	if err != nil {
		return fmt.Errorf("user info error: %w", err)
	}
	log.Printf("User: %s (Uid: %s, Gid: %s)", currentUser.Username, currentUser.Uid, currentUser.Gid)

	// OS Info
	hostInfo, err := host.Info()
	if err != nil {
		return fmt.Errorf("host info error: %w", err)
	}
	log.Printf("OS: %s %s (Arch: %s)", hostInfo.Platform, hostInfo.PlatformVersion, runtime.GOARCH)

	// Memory
	vMem, err := mem.VirtualMemory()
	if err != nil {
		return fmt.Errorf("memory info error: %w", err)
	}
	log.Printf("Memory: Used: %v MB / Total: %v MB", vMem.Used/1024/1024, vMem.Total/1024/1024)

	// CPU
	cpuInfo, err := cpu.Info()
	if err != nil {
		return fmt.Errorf("cpu info error: %w", err)
	}
	physicalCores, err := cpu.Counts(false)
	if err != nil {
		return fmt.Errorf("physical core count error: %w", err)
	}
	logicalCores, err := cpu.Counts(true)
	if err != nil {
		return fmt.Errorf("logical core count error: %w", err)
	}
	if len(cpuInfo) > 0 {
		log.Printf("CPU: %s", cpuInfo[0].ModelName)
		log.Printf("  Cores: %d physical, %d logical", physicalCores, logicalCores)
	}
	log.Printf("  Go is configured to use up to %d cores", runtime.GOMAXPROCS(0))

	// Disk (Root)
	diskInfo, err := disk.Usage("/")
	if err != nil {
		// On Windows, "/" might default to C:, but explicit handling might be needed for other drives
		log.Printf("Disk info warning: %v", err)
	} else {
		log.Printf("Disk (/): Used: %v GB / Total: %v GB", diskInfo.Used/1024/1024/1024, diskInfo.Total/1024/1024/1024)
	}

	return nil
}

func initDB(dbPath string) error {
	// modernc.org/sqlite registers the "sqlite" driver
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	// Create a sample table to ensure write capability
	query := `
	CREATE TABLE IF NOT EXISTS startup_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		message TEXT
	);`
	if _, err := db.Exec(query); err != nil {
		return fmt.Errorf("create table failed: %w", err)
	}

	// Log this startup
	_, err = db.Exec("INSERT INTO startup_log (message) VALUES (?)", "Application started")
	if err != nil {
		log.Printf("Warning: Failed to write to DB: %v", err)
	} else {
		log.Println("Database connected and startup logged successfully.")
	}

	return nil
}

func startServer(cfg *Config) {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Welcome to GUT (Go Universal Template)\n")
		fmt.Fprintf(w, "OS: %s\n", runtime.GOOS)
		fmt.Fprintf(w, "Arch: %s\n", runtime.GOARCH)
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	if cfg.Server.UseTLS {
		if cfg.Server.CertFile == "" || cfg.Server.KeyFile == "" {
			log.Fatal("TLS enabled but cert_file or key_file is missing in config")
		}
		log.Printf("Serving HTTPS on %s", addr)
		if err := server.ListenAndServeTLS(cfg.Server.CertFile, cfg.Server.KeyFile); err != nil {
			log.Fatalf("HTTPS Server error: %v", err)
		}
	} else {
		log.Printf("Serving HTTP on %s", addr)
		if err := server.ListenAndServe(); err != nil {
			log.Fatalf("HTTP Server error: %v", err)
		}
	}
}