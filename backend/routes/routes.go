package routes

import (
    "net/http"
    "strings"
    "urlshortner/backend/controller"
)

func RegisterRoutes() *http.ServeMux {
    mux := http.NewServeMux()

    // Handle POST /shorturls - Create short URL
    mux.HandleFunc("/shorturls", func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodPost {
            controller.CreateShortURL(w, r)
            return
        }
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    })

    // Handle GET /shorturls/:shortcode - Get statistics
    mux.HandleFunc("/shorturls/", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }
        
        shortcode := strings.TrimPrefix(r.URL.Path, "/shorturls/")
        if shortcode == "" {
            http.Error(w, "Shortcode required", http.StatusBadRequest)
            return
        }
        
        controller.GetShortURLStats(w, r, shortcode)
    })

    // Handle /:shortcode - Redirect to original URL
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path == "/" {
            w.WriteHeader(http.StatusOK)
            w.Write([]byte("URL Shortener API"))
            return
        }
        controller.RedirectShortURL(w, r)
    })

    return mux
}
