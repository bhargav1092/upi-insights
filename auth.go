package main

import (
	"crypto/subtle"
	"net/http"
	"os"
)

// Simple authentication middleware
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get credentials from environment or use defaults
		expectedUser := os.Getenv("AUTH_USER")
		expectedPass := os.Getenv("AUTH_PASS")
		
		if expectedUser == "" {
			expectedUser = "admin"
		}
		if expectedPass == "" {
			expectedPass = "changeme123"  // CHANGE THIS!
		}

		user, pass, ok := r.BasicAuth()

		// Use constant time comparison to prevent timing attacks
		if !ok ||
			subtle.ConstantTimeCompare([]byte(user), []byte(expectedUser)) != 1 ||
			subtle.ConstantTimeCompare([]byte(pass), []byte(expectedPass)) != 1 {
			
			w.Header().Set("WWW-Authenticate", `Basic realm="UPI Insights Login"`)
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Unauthorized - Please login\n"))
			return
		}

		next(w, r)
	}
}

// Protect the upload endpoint
// In upload_server.go, change:
// http.HandleFunc("/upload", handleUpload)
// To:
// http.HandleFunc("/upload", authMiddleware(handleUpload))
