package model

import "gorm.io/gorm"

// Testimonial represents a client testimonial
type Testimonial struct {
	gorm.Model
	ClientName string `json:"client_name"`
	Role       string `json:"role"`
	Company    string `json:"company"`
	Quote      string `json:"quote"`
	Avatar     string `json:"avatar"`  // URL to avatar image
	Rating     int    `json:"rating"`  // 1-5 stars
	Order      int    `json:"order"`   // Display order
	IsActive   bool   `json:"is_active"`
}
