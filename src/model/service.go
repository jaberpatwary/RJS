package model

import "gorm.io/gorm"

// Service represents a consulting service offering
type Service struct {
	gorm.Model
	Title       string `json:"title"`
	Icon        string `json:"icon"`        // emoji or icon class
	Description string `json:"description"` // Short description
	Features    string `json:"features"`    // Comma-separated feature list
	Order       int    `json:"order"`       // Display order
	IsActive    bool   `json:"is_active"`
}
