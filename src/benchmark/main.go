package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	isServer     = false
	logger       *slog.Logger
	otelEndpoint string
	certPath     string
)

type benchmarkParameters struct {
	clientThreads    int
	clientIterations int
	clientDuration   time.Duration
}

func main() {
	// Parse command line options first to get debug flag
	debug := flag.Bool("debug", false, "Enable debug logging")

	// General Options
	role := flag.String("role", "", "Role of the program (client or server)")
	protocol := flag.String("protocol", "", "The expected protocol, http1, http2, or gRPC.")
	otel := flag.String("otel_endpoint", "127.0.0.1:4317", "Endpoint for submitting OpenTelemetry metrics to, default is 127.0.0.1:4317")

	// Server Options
	useHTTPS := flag.Bool("https", false, "Whether the server should initialize with TLS certificates (default is false)")
	serverPort := flag.Uint("port", 8080, "Port for serving on")
	certDir := flag.String("cert_dir", "../certs", "Directory containing TLS certificates (cert.pem and key.pem), default is ../certs")
	// \/ Currently unused, was used to load entire mockup, abandoned in favor of manual definitions in demoObjects
	// mockup := flag.String("mockup", "public-rackmount1", "Name of mockup to serve, must exist in mockups folder (default is public-rackmount1)")

	// Client Options
	serverAddress := flag.String("target", "http://127.0.0.1:8080", "Address of remote instance to connect to, default is http://127.0.0.1:8080")
	resourceType := flag.String("resource_type", "/redfish/v1/AccountService", "Resource type to request (e.g., '/redfish/v1/AccountService', '/redfish/v1/', '/redfish/v1/Managers/BMC')")
	clientThreads := flag.Uint("client_threads", 1, "Number of client connection threads to use (default is 1)")
	clientIterations := flag.Uint("client_iterations", 0, "Number of requests each client thread makes before exiting (default is 100)")
	clientDuration := flag.Duration("client_duration", 0, "Duration to run the benchmark for (e.g., '30s', '2m') - mutually exclusive with client_iterations")

	flag.Parse()

	otelEndpoint = *otel
	certPath = *certDir

	// Initialize structured logger with appropriate level
	logLevel := slog.LevelInfo
	if *debug {
		slog.Info("Logging with debug level")
		logLevel = slog.LevelDebug
	}
	logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)

	// Initialize global variables and validate options
	if *role != "client" && *role != "server" {
		slog.Error("Role flag is required", "valid_values", []string{"client", "server"})
		os.Exit(1)
	}
	isServer = (*role == "server")
	testName := *protocol + "-" + *role + "-" + uuid.NewString() // eg http1-server-xxxx-xxxx-xxxx-xxxx
	defer func() { slog.Info(testName) }()

	validProtocols := []string{"http1", "http2", "gRPC"}
	if *protocol == "" || !slices.Contains(validProtocols, *protocol) {
		slog.Error("Protocol must be specified", "valid_protocols", validProtocols)
		os.Exit(1)
	}

	// Log the configuration for reference
	slog.Info("Starting benchmark with configuration",
		"role", *role,
		"protocol", *protocol,
		"otel_endpoint", *otel,
		"debug", *debug,
		"server_port", *serverPort,
		"use_https", *useHTTPS,
		"cert_dir", *certDir,
		"server_address", *serverAddress,
		"resource_type", *resourceType,
		"client_threads", *clientThreads,
		"client_iterations", *clientIterations,
		"client_duration", *clientDuration,
		"test_name", testName)

	if !isServer {
		if *clientIterations > 0 && *clientDuration > 0 {
			slog.Error("Cannot specify both client_iterations and client_duration - they are mutually exclusive")
			os.Exit(1)
		}
		if *clientIterations == 0 && *clientDuration == 0 {
			slog.Error("Must specify either client_iterations or client_duration")
			os.Exit(1)
		}
	}

	// Begin the appropriate program based on parsed options
	if isServer {
		switch *protocol {
		case "http1", "http2":
			restServer(*serverPort, *useHTTPS, testName)
		case "gRPC":
			grpcServer(*serverPort, *useHTTPS, testName)
		}
	} else {
		settings := benchmarkParameters{
			clientIterations: int(*clientIterations),
			clientThreads:    int(*clientThreads),
			clientDuration:   *clientDuration,
		}

		switch *protocol {
		case "http1", "http2":
			restClient(*serverAddress, settings, (*protocol == "http2"), testName)
		case "gRPC":
			grpcClient(*serverAddress, settings, *useHTTPS, testName, *resourceType)
		}
	}
}

// Now unused
func loadMockup(mockupName string) map[string]interface{} {
	// Open the mockup file and create a map to store all JSON resources by their URL path
	data := make(map[string]interface{})
	mockupPath := "../mockups/" + mockupName

	slog.Info("Loading mockup", "path", mockupPath)

	// Check if mockup directory exists
	if _, err := os.Stat(mockupPath); os.IsNotExist(err) {
		slog.Error("Mockup directory not found", "path", mockupPath)
		os.Exit(1)
	}

	// Walk the mockup directory to find all index.json files
	startTime := time.Now()
	err := filepath.Walk(mockupPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && info.Name() == "index.json" {
			file, err := os.Open(path)
			if err != nil {
				return fmt.Errorf("failed to open %s: %v", path, err)
			}
			defer file.Close()

			// Read content
			bytes, err := io.ReadAll(file)
			if err != nil {
				return fmt.Errorf("failed to read %s: %v", path, err)
			}

			// Unmarshal JSON
			var resource interface{}
			if err := json.Unmarshal(bytes, &resource); err != nil {
				return fmt.Errorf("failed to unmarshal %s: %v", path, err)
			}

			// Calculate URL path - remove mockupPath prefix and ".json" suffix
			relPath := strings.TrimPrefix(path, mockupPath)
			relPath = strings.TrimSuffix(relPath, "/index.json")
			relPath = "/redfish/v1" + relPath
			if relPath == "" {
				relPath = "/redfish/v1/"
			}

			// Store in map
			data[relPath] = resource
			slog.Debug("Loaded resource", "url_path", relPath, "file_path", path)
		}
		return nil
	})

	if err != nil {
		slog.Error("Error walking mockup directory", "error", err)
		os.Exit(1)
	}

	slog.Info("Mockup loading completed",
		"resource_count", len(data),
		"duration", time.Since(startTime))

	return data
}
