package main

// Import required packages
import (
	"encoding/json"
	"github.com/harsh-rajawat/nexra-gateway/internal/middleware"
	"log"
	"net/http"
	"os"
	"runtime"
	"time"
)

// Build Information
const (
	ServiceName = "Nexra Gateway"
	Version     = "0.0.1"
)

// Application start time used for uptime calculation
var StartTime = time.Now()

type HealthResponse struct {
	Status    string `json:"status"`    // Service health status
	Service   string `json:"service"`   // Service name
	Version   string `json:"version"`   // Current version
	Uptime    string `json:"uptime"`    // Server uptime
	Timestamp string `json:"timestamp"` // Current UTC timestamp
	GoVersion string `json:"go_version"`
}

// HealthCheck health endpoint handler
func HealthCheck(w http.ResponseWriter, r *http.Request) {

	// Security & API Design
	// Only GET request are allowed
	// POST, PUT, DELETE are rejected
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	// Response object creation
	// Health Response
	response := HealthResponse{
		Status:    "ok",
		Service:   ServiceName,
		Version:   Version,
		Uptime:    time.Since(StartTime).Round(time.Second).String(),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		GoVersion: runtime.Version(),
	}

	// HTTP Status Code 200 OK
	w.WriteHeader(http.StatusOK)

	// Convert struct to JSON and send response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		// If JSON encode fails, print error to server logs
		log.Printf("json encode error: %v", err)
	}
}

func main() {

	// Agar port set hain : PORT=9000 to server 9000 pe chalega
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	// ------------------------------------------------------------------------------------------------------
	//   ROUTER REGISTRATION

	// ------------------------------------------------------------------------------------------------------
	// Create HTTP router
	// Router maps incoming requests to handlers
	//  GET /health request aayegi  http://localhost:8080/health  toh Healthfunction execute hoga

	mux := http.NewServeMux()

	mux.HandleFunc("/health", HealthCheck)

	// --------------------------------------------------------------------------------------------------
	// PS HTTP Server configuration

	// ---------------------------------------------------------------------------------------------------
	server := &http.Server{

		// Server kis port pe chalega
		Addr: ":" + port,

		// Wrap router with logging middleware
		Handler: middleware.RequestIDMiddleware(
			middleware.RecoveryMiddleware(
				middleware.LoggingMiddleware(mux),
			),
		),

		// Client ko request bhejne ke liye maximum 5 Sec
		ReadTimeout: 5 * time.Second,

		ReadHeaderTimeout: 2 * time.Second,

		// Response likhne le liye maximum 5 Sec
		WriteTimeout: 5 * time.Second,

		// Keep Alive connection idle rehne ka max-time
		IdleTimeout: 30 * time.Second,
	}

	// -----------------------------------------------------------------------------------------------------
	//   Startup Logs

	// ----------------------------------------------------------------------------------------------------
	log.Printf(
		"%s v%s starting on port %s",
		ServiceName,
		Version,
		port,
	)
	// ------------------------------------------------------------------------------------------------------
	// Start HTTP Server

	// -------------------------------------------------------------------------------------------------
	// Agar startup fail ho jaye to application band kar do
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
