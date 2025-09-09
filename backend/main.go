package main

import (
    "log"
    "net/http"
    "urlshortner/backend/database"
    "urlshortner/backend/routes"
    "urlshortner/middleware/logger"
)

func main() {
    // Initialize logger
    
    
    // Connect to database and run migrations
    if err := database.Connect(); err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    defer database.CloseDB()
    
    // Setup routes
    mux := routes.RegisterRoutes()
    
    // Start server
    logger.Log("backend", "info", "server", "Starting server on :8080")
    if err := http.ListenAndServe(":8080", mux); err != nil {
        log.Fatal("Server failed to start:", err)
    }
}
