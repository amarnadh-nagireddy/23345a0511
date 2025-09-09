package database

import (
    
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
    "urlshortner/backend/models"
    myLogger "urlshortner/middleware/logger"
)

var DB *gorm.DB

// Connect establishes database connection and runs migrations
func Connect() error {
    // Update this DSN with your database credentials
    dsn := "host=localhost user=postgres password=root dbname=shortener port=5432 sslmode=disable TimeZone=Asia/Kolkata"
    
    var err error
    DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Info), // Enable SQL logging for debugging
    })
    
    if err != nil {
        myLogger.Log("backend", "error", "db", "Failed to connect to database: "+err.Error())
        return err
    }
    
    myLogger.Log("backend", "info", "db", "Database connected successfully")
    
    // Run migrations automatically
    if err := runMigrations(); err != nil {
        myLogger.Log("backend", "error", "db", "Migration failed: "+err.Error())
        return err
    }
    
    // Add performance indexes
    addDatabaseIndexes()
    
    myLogger.Log("backend", "info", "db", "Database setup completed successfully")
    return nil
}

// runMigrations runs all necessary database migrations
func runMigrations() error {
    myLogger.Log("backend", "info", "db", "Starting database migrations...")
    
    // Auto migrate the models in correct order (parent tables first)
    if err := DB.AutoMigrate(&models.ShortURL{}); err != nil {
        myLogger.Log("backend", "error", "db", "Failed to migrate ShortURL table: "+err.Error())
        return err
    }
    
    if err := DB.AutoMigrate(&models.Click{}); err != nil {
        myLogger.Log("backend", "error", "db", "Failed to migrate Click table: "+err.Error())
        return err
    }
    
    myLogger.Log("backend", "info", "db", "Database migrations completed successfully")
    return nil
}

// addDatabaseIndexes adds performance indexes
func addDatabaseIndexes() {
    myLogger.Log("backend", "info", "db", "Adding database indexes...")
    
    // Add composite index for better query performance on clicks
    if err := DB.Exec("CREATE INDEX IF NOT EXISTS idx_clicks_short_url_clicked_at ON clicks(short_url_id, clicked_at DESC)").Error; err != nil {
        myLogger.Log("backend", "warning", "db", "Failed to create composite index on clicks: "+err.Error())
    }
    
    // Add index on expiry for cleanup queries
    if err := DB.Exec("CREATE INDEX IF NOT EXISTS idx_short_urls_expiry ON short_urls(expiry)").Error; err != nil {
        myLogger.Log("backend", "warning", "db", "Failed to create expiry index: "+err.Error())
    }
    
    // Add index on shortcode for faster lookups (if not already created by GORM)
    if err := DB.Exec("CREATE INDEX IF NOT EXISTS idx_short_urls_shortcode ON short_urls(short_code)").Error; err != nil {
        myLogger.Log("backend", "warning", "db", "Failed to create shortcode index: "+err.Error())
    }
    
    myLogger.Log("backend", "info", "db", "Database indexes created successfully")
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
    return DB
}

// CloseDB closes the database connection
func CloseDB() error {
    if DB != nil {
        sqlDB, err := DB.DB()
        if err != nil {
            return err
        }
        return sqlDB.Close()
    }
    return nil
}

// CleanupExpiredURLs removes expired URLs and their associated clicks
func CleanupExpiredURLs() error {
    myLogger.Log("backend", "info", "db", "Starting cleanup of expired URLs...")
    
    result := DB.Where("expiry < NOW()").Delete(&models.ShortURL{})
    if result.Error != nil {
        myLogger.Log("backend", "error", "db", "Failed to cleanup expired URLs: "+result.Error.Error())
        return result.Error
    }
    
    if result.RowsAffected > 0 {
        myLogger.Log("backend", "info", "db", "Cleaned up expired URLs: "+string(rune(result.RowsAffected)))
    }
    
    return nil
}

// GetDatabaseStats returns basic database statistics
func GetDatabaseStats() (map[string]int64, error) {
    stats := make(map[string]int64)
    
    var totalURLs int64
    if err := DB.Model(&models.ShortURL{}).Count(&totalURLs).Error; err != nil {
        return nil, err
    }
    
    var totalClicks int64
    if err := DB.Model(&models.Click{}).Count(&totalClicks).Error; err != nil {
        return nil, err
    }
    
    var expiredURLs int64
    if err := DB.Model(&models.ShortURL{}).Where("expiry < NOW()").Count(&expiredURLs).Error; err != nil {
        return nil, err
    }
    
    stats["total_urls"] = totalURLs
    stats["total_clicks"] = totalClicks
    stats["expired_urls"] = expiredURLs
    stats["active_urls"] = totalURLs - expiredURLs
    
    return stats, nil
}
