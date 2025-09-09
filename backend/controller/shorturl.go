package controller

import (
    "encoding/json"
    "net/http"
    "time"
    "math/rand"
    "strings"
    "urlshortner/backend/database"
    "urlshortner/backend/models"
    "urlshortner/middleware/logger"
)

// Request and Response structs
type CreateShortURLRequest struct {
    URL       string `json:"url"`
    Validity  int    `json:"validity"`
    ShortCode string `json:"shortcode"`
}

type CreateShortURLResponse struct {
    ShortLink string    `json:"shortLink"`
    Expiry    time.Time `json:"expiry"`
}

type ClickData struct {
    Timestamp string `json:"timestamp"`
    Source    string `json:"source"`
    Location  string `json:"location"`
}

type StatsResponse struct {
    TotalClicks int         `json:"totalClicks"`
    OriginalURL string      `json:"originalUrl"`
    CreatedAt   time.Time   `json:"createdAt"`
    ExpiryDate  time.Time   `json:"expiryDate"`
    ClickData   []ClickData `json:"clickData"`
}

// POST /shorturls - Create Short URL
func CreateShortURL(w http.ResponseWriter, r *http.Request) {
    var req CreateShortURLRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        logger.Log("backend", "error", "handler", "Invalid request payload: "+err.Error())
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }

    // Validate required URL field
    if req.URL == "" {
        logger.Log("backend", "error", "handler", "URL field is required")
        http.Error(w, "URL is required", http.StatusBadRequest)
        return
    }

    // Set default validity if not provided
    if req.Validity == 0 {
        req.Validity = 30
    }

    // Generate shortcode if not provided
    if req.ShortCode == "" {
        req.ShortCode = generateShortCode()
    }

    // Check if shortcode already exists
    var existingShort models.ShortURL
    if err := database.DB.Where("short_code = ?", req.ShortCode).First(&existingShort).Error; err == nil {
        logger.Log("backend", "error", "handler", "Shortcode already exists: "+req.ShortCode)
        http.Error(w, "Shortcode already exists", http.StatusConflict)
        return
    }

    // Create new short URL
    short := models.ShortURL{
        URL:       req.URL,
        ShortCode: req.ShortCode,
        Expiry:    time.Now().Add(time.Duration(req.Validity) * time.Minute),
        CreatedAt: time.Now(),
    }

    if err := database.DB.Create(&short).Error; err != nil {
        logger.Log("backend", "error", "db", "Failed to insert URL: "+err.Error())
        http.Error(w, "Database error", http.StatusInternalServerError)
        return
    }

    resp := CreateShortURLResponse{
        ShortLink: "http://localhost:8080/" + short.ShortCode,
        Expiry:    short.Expiry,
    }
    
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(resp)
    logger.Log("backend", "info", "handler", "Short URL created successfully: "+short.ShortCode)
}

// GET /shorturls/:shortcode - Get Statistics
func GetShortURLStats(w http.ResponseWriter, r *http.Request, shortcode string) {
    var short models.ShortURL
    if err := database.DB.Where("short_code = ?", shortcode).First(&short).Error; err != nil {
        logger.Log("backend", "error", "db", "Short URL not found: "+shortcode)
        http.Error(w, "Short URL not found", http.StatusNotFound)
        return
    }

    // Get click statistics with proper error handling
    var clicks []models.Click
    var totalClicks int64
    
    // Get total count first
    if err := database.DB.Model(&models.Click{}).Where("short_url_id = ?", short.ID).Count(&totalClicks).Error; err != nil {
        logger.Log("backend", "error", "db", "Failed to count clicks: "+err.Error())
        totalClicks = 0
    }
    
    // Get detailed click data ordered by most recent first
    if err := database.DB.Where("short_url_id = ?", short.ID).Order("clicked_at DESC").Find(&clicks).Error; err != nil {
        logger.Log("backend", "error", "db", "Failed to retrieve clicks: "+err.Error())
        clicks = []models.Click{}
    }

    // Convert clicks to response format
    clickData := make([]ClickData, len(clicks))
    for i, click := range clicks {
        clickData[i] = ClickData{
            Timestamp: click.ClickedAt.Format(time.RFC3339),
            Source:    click.Source,
            Location:  click.Location,
        }
    }

    stats := StatsResponse{
        TotalClicks: int(totalClicks),
        OriginalURL: short.URL,
        CreatedAt:   short.CreatedAt,
        ExpiryDate:  short.Expiry,
        ClickData:   clickData,
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(stats)
    logger.Log("backend", "info", "handler", "Statistics retrieved for shortcode: "+shortcode)
}

// GET /:shortcode - Redirect to Original URL
func RedirectShortURL(w http.ResponseWriter, r *http.Request) {
    code := strings.TrimPrefix(r.URL.Path, "/")
    if code == "" {
        http.Error(w, "Shortcode required", http.StatusBadRequest)
        return
    }

    var short models.ShortURL
    if err := database.DB.Where("short_code = ?", code).First(&short).Error; err != nil {
        logger.Log("backend", "error", "db", "Short URL not found: "+code)
        http.Error(w, "Short URL not found", http.StatusNotFound)
        return
    }

    // Check if URL has expired
    if time.Now().After(short.Expiry) {
        logger.Log("backend", "warning", "handler", "Short URL expired: "+code)
        http.Error(w, "Short URL expired", http.StatusGone)
        return
    }

    // Record the click for statistics
    click := models.Click{
        ShortURLID: short.ID,
        ClickedAt:  time.Now(),
        Source:     getSource(r),
        Location:   getLocation(r),
        CreatedAt:  time.Now(),
    }
    
    // Record click in database with error handling
    if err := database.DB.Create(&click).Error; err != nil {
        logger.Log("backend", "error", "db", "Failed to record click: "+err.Error())
        // Don't fail the redirect, but log the error
    } else {
        logger.Log("backend", "info", "handler", "Click recorded for shortcode: "+code)
    }

    // Perform the redirect
    http.Redirect(w, r, short.URL, http.StatusFound)
    logger.Log("backend", "info", "handler", "Redirected shortcode: "+code+" to "+short.URL)
}

// Helper function to generate a random shortcode
func generateShortCode() string {
    const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
    const length = 6
    
    rand.Seed(time.Now().UnixNano())
    result := make([]byte, length)
    for i := range result {
        result[i] = charset[rand.Intn(len(charset))]
    }
    return string(result)
}

// Helper function to extract source/referrer
func getSource(r *http.Request) string {
    referer := r.Header.Get("Referer")
    if referer == "" {
        return "direct"
    }
    return referer
}

// Helper function to extract client location/IP
func getLocation(r *http.Request) string {
    // Try different headers for client IP
    ip := r.Header.Get("X-Forwarded-For")
    if ip != "" {
        // X-Forwarded-For can contain multiple IPs, take the first one
        ips := strings.Split(ip, ",")
        if len(ips) > 0 {
            return strings.TrimSpace(ips[0])
        }
    }
    
    ip = r.Header.Get("X-Real-IP")
    if ip != "" {
        return ip
    }
    
    ip = r.Header.Get("CF-Connecting-IP") // Cloudflare
    if ip != "" {
        return ip
    }
    
    // Fallback to RemoteAddr
    ip = r.RemoteAddr
    if ip != "" {
        // RemoteAddr includes port, extract just IP
        if colonIndex := strings.LastIndex(ip, ":"); colonIndex != -1 {
            return ip[:colonIndex]
        }
        return ip
    }
    
    return "unknown"
}
