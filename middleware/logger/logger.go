package logger

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// LogPayload defines the structure of the log message
type LogPayload struct {
	Stack   string `json:"stack"`
	Level   string `json:"level"`
	Package string `json:"package"`
	Message string `json:"message"`
}

// Log sends logs to external test server API
func Log(stack, level, pkg, message string) {
	payload := LogPayload{
		Stack:   stack,
		Level:   level,
		Package: pkg,
		Message: message,
	}

	jsonData, _ := json.Marshal(payload)
	// Assume test log server is running at this URL
	logServer := "http://localhost:5000/logs"

	resp, err := http.Post(logServer, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Failed to send log: %v", err)
		return
	}
	defer resp.Body.Close()

	log.Printf("📘 Log sent: [%s] %s - %s", level, pkg, message)
}

// Middleware to log each request
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		Log("backend", "info", "middleware", "Incoming request: "+r.Method+" "+r.URL.Path)

		next.ServeHTTP(w, r)

		duration := time.Since(start)
		Log("backend", "info", "middleware", "Request processed in "+duration.String())
	})
}
