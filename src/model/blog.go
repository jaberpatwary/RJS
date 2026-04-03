package model

import "gorm.io/gorm"

// BlogPost stores consulting blog articles
type BlogPost struct {
	gorm.Model
	Title     string `json:"title"`
	Slug      string `json:"slug" gorm:"uniqueIndex"`
	Excerpt   string `json:"excerpt"`   // Short preview
	Content   string `json:"content"`   // Full HTML/markdown content
	CoverImage string `json:"cover_image"` // URL
	Author    string `json:"author"`
	Tags      string `json:"tags"`      // Comma-separated
	Published bool   `json:"published"`
	Order     int    `json:"order"`
}
