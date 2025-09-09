package models

import (
    "time"
    "gorm.io/gorm"
)

// ShortURL represents a shortened URL record
type ShortURL struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    URL       string         `gorm:"type:text;not null" json:"url"`
    ShortCode string         `gorm:"unique;not null;index;size:20" json:"shortcode"`
    Expiry    time.Time      `gorm:"not null" json:"expiry"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
    
    // Relationship - one ShortURL has many Clicks
    Clicks []Click `gorm:"foreignKey:ShortURLID;constraint:OnDelete:CASCADE" json:"clicks,omitempty"`
}

// Click represents a click/access record for statistics
type Click struct {
    ID         uint      `gorm:"primaryKey" json:"id"`
    ShortURLID uint      `gorm:"not null;index" json:"short_url_id"`
    ClickedAt  time.Time `gorm:"not null" json:"clicked_at"`
    Source     string    `gorm:"size:500" json:"source"`     // Referer or "direct"
    Location   string    `gorm:"size:100" json:"location"`   // IP address or location
    CreatedAt  time.Time `json:"created_at"`
    
    // Relationship - each Click belongs to a ShortURL
    ShortURL ShortURL `gorm:"foreignKey:ShortURLID" json:"short_url,omitempty"`
}

// TableName overrides the table name for ShortURL
func (ShortURL) TableName() string {
    return "short_urls"
}

// TableName overrides the table name for Click
func (Click) TableName() string {
    return "clicks"
}
