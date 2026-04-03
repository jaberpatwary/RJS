package model

import "gorm.io/gorm"

// ContactMessage stores incoming contact form submissions
type ContactMessage struct {
	gorm.Model
	Name    string `json:"name"`
	Email   string `json:"email"`
	Company string `json:"company"`
	Budget  string `json:"budget"`
	Message string `json:"message"`
	IsRead  bool   `json:"is_read"`
}
