package middleware

import (
	"log"
	"net/http"
	"runtime/debug"
)

// RecoveryMiddleware prevents server crashes caused by panics.
func RecoveryMiddleware(next http.Handler) http.Handler {

	// Return a new handler
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Recover from any panic in the handler chain
		defer func() {

			// Check if a panic occurred
			if err := recover(); err != nil {

				// Log panic details
				log.Printf(
					"[PANIC] method=%s path=%s error=%v\n%s",
					r.Method,
					r.URL.Path,
					err,
					debug.Stack(),
				)

				// Return generic error response
				http.Error(
					w,
					"internal server error",
					http.StatusInternalServerError,
				)
			}
		}()

		// Execute next handler
		next.ServeHTTP(w, r)
	})
}

// ======================================================
// Future Improvements
// ======================================================
//
// TODO: Return JSON error responses.
//
// Current:
// internal server error
//
// Future:
// {
//   "error": "internal server error"
// }
//
// ------------------------------------------------------
//
// TODO: Add Request ID support.
//
// Example:
// request_id=abc123xyz
//
// Helps correlate panic logs with request logs.
//
// ------------------------------------------------------
//
// TODO: Add Structured Logging.
//
// Example:
//
// {
//   "level":"error",
//   "request_id":"abc123",
//   "method":"GET",
//   "path":"/health",
//   "error":"database connection failed"
// }
//
// ------------------------------------------------------
//
// TODO: Send panic metrics to Prometheus.
//
// Example:
// panic_count_total
//
// Useful for monitoring production incidents.
//
// ------------------------------------------------------
//
// TODO: Add alert integration.
//
// Examples:
// - Slack Alerts
// - Discord Alerts
// - PagerDuty
//
// Critical panics can trigger notifications.
//
// ------------------------------------------------------
//
// TODO: Hide sensitive information from logs.
//
// Prevent accidental logging of:
// - Passwords
// - Tokens
// - API Keys
//
// ------------------------------------------------------
//
// TODO: Add custom error pages.
//
// Example:
// 500 Internal Server Error
//
// Instead of default http.Error response.
//
// ======================================================
