package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// Context key type
// Custom type use karte hain taaki context key collision na ho
type contextKey string

// Request ID context key
const RequestIDKey contextKey = "request_id"

// generateRequestID creates a random unique ID
func generateRequestID() string {

	// 8 random bytes allocate karo
	b := make([]byte, 8)

	// Random bytes fill karo
	_, err := rand.Read(b)

	// Agar random generation fail ho jaye
	if err != nil {
		return "unknown"
	}

	// Bytes ko readable hex string me convert karo
	return hex.EncodeToString(b)
}

// RequestIDMiddleware generates and stores request ID
func RequestIDMiddleware(next http.Handler) http.Handler {

	// Return new handler
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Unique request ID generate karo
		requestID := generateRequestID()

		// Context me request ID store karo
		ctx := context.WithValue(
			r.Context(),
			RequestIDKey,
			requestID,
		)

		// Response header me bhi bhejo
		w.Header().Set(
			"X-Request-ID",
			requestID,
		)

		// Updated context ke saath next handler execute karo
		next.ServeHTTP(
			w,
			r.WithContext(ctx),
		)
	})
}
