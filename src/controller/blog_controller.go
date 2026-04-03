package controller

import (
	"app/src/model"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type BlogController struct {
	DB *gorm.DB
}

func NewBlogController(db *gorm.DB) *BlogController {
	return &BlogController{DB: db}
}

func (bc *BlogController) EnsureDefaults() {
	var count int64
	bc.DB.Model(&model.BlogPost{}).Count(&count)
	if count == 0 {
		posts := []model.BlogPost{
			{
				Title:      "Why Your Business Needs a Technology Roadmap in 2026",
				Slug:       "technology-roadmap-2026",
				Excerpt:    "A well-defined tech roadmap isn't just a plan — it's the foundation of competitive advantage. Here's how to build one that actually works.",
				Content:    "<p>In an era of rapid digital disruption, businesses without a clear technology strategy are flying blind. A technology roadmap gives your organization direction, aligns teams, and ensures every investment ties back to measurable outcomes.</p><h2>What Is a Technology Roadmap?</h2><p>A technology roadmap is a strategic document that outlines the technology initiatives your organization will undertake over a defined period, typically 1–3 years. It connects your business goals to specific technical capabilities.</p><h2>Key Components</h2><ul><li>Current state assessment</li><li>Target state vision</li><li>Gap analysis</li><li>Initiative prioritization</li><li>Timeline and milestones</li><li>Resource planning</li></ul>",
				CoverImage: "https://images.unsplash.com/photo-1497366216548-37526070297c?w=800&auto=format&fit=crop",
				Author:     "RJS Consulting",
				Tags:       "Strategy,Roadmap,Digital Transformation",
				Published:  true,
				Order:      1,
			},
			{
				Title:      "Cloud Migration Done Right: Lessons from the Field",
				Slug:       "cloud-migration-lessons",
				Excerpt:    "Moving to the cloud is not just a lift-and-shift exercise. Learn from real-world migrations what works, what fails, and how to avoid costly mistakes.",
				Content:    "<p>Cloud migration is one of the most transformative — and potentially disruptive — initiatives a company can undertake. Over the past five years, we've guided dozens of enterprises through this journey.</p><h2>The Biggest Mistakes</h2><p>Most failed migrations share a common root cause: underestimating complexity. Teams often assume cloud is simply a different place to run the same software. It's not.</p><h2>What Actually Works</h2><ul><li>Start with a thorough workload assessment</li><li>Choose the right migration pattern for each app</li><li>Build security in from day one</li><li>Establish FinOps practices early</li></ul>",
				CoverImage: "https://images.unsplash.com/photo-1544197150-b99a580bb7a8?w=800&auto=format&fit=crop",
				Author:     "RJS Consulting",
				Tags:       "Cloud,Migration,Infrastructure",
				Published:  true,
				Order:      2,
			},
			{
				Title:      "Building High-Performance APIs with Go and Fiber",
				Slug:       "high-performance-apis-go-fiber",
				Excerpt:    "Go's concurrency model and Fiber's zero-allocation design make for an incredibly powerful combination for building enterprise-grade APIs.",
				Content:    "<p>When performance matters — and it always does in production — the choice of language and framework has real consequences. Go, backed by the Fiber framework, delivers throughput numbers that consistently outperform traditional stacks.</p><h2>Why Go?</h2><p>Go was designed for systems programming. Its goroutine-based concurrency model allows you to handle tens of thousands of concurrent connections with minimal memory overhead.</p><h2>Fiber Framework</h2><p>Built on top of fasthttp, Fiber is purpose-built for high-throughput HTTP workloads. It borrows Express.js-style developer ergonomics without sacrificing performance.</p>",
				CoverImage: "https://images.unsplash.com/photo-1555099962-4199c345e5dd?w=800&auto=format&fit=crop",
				Author:     "RJS Consulting",
				Tags:       "Go,API,Backend,Performance",
				Published:  true,
				Order:      3,
			},
		}
		bc.DB.Create(&posts)
	}
}

// GetPosts returns all published posts (public)
func (bc *BlogController) GetPosts(c *fiber.Ctx) error {
	bc.EnsureDefaults()
	var posts []model.BlogPost
	bc.DB.Where("published = ?", true).Order("\"order\" asc, id desc").Find(&posts)
	return c.JSON(posts)
}

// GetPostBySlug returns a single post by slug (public)
func (bc *BlogController) GetPostBySlug(c *fiber.Ctx) error {
	slug := c.Params("slug")
	var post model.BlogPost
	if err := bc.DB.Where("slug = ? AND published = ?", slug, true).First(&post).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Post not found"})
	}
	return c.JSON(post)
}

// GetAllPosts returns all posts for admin
func (bc *BlogController) GetAllPosts(c *fiber.Ctx) error {
	var posts []model.BlogPost
	bc.DB.Order("id desc").Find(&posts)
	return c.JSON(posts)
}

// AddPost creates a new post
func (bc *BlogController) AddPost(c *fiber.Ctx) error {
	var post model.BlogPost
	if err := c.BodyParser(&post); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	// Auto-generate slug if empty
	if post.Slug == "" {
		post.Slug = slugify(post.Title)
	}
	if result := bc.DB.Create(&post); result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not create post"})
	}
	return c.JSON(post)
}

// UpdatePost updates a post
func (bc *BlogController) UpdatePost(c *fiber.Ctx) error {
	id := c.Params("id")
	var post model.BlogPost
	if err := bc.DB.First(&post, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Post not found"})
	}
	if err := c.BodyParser(&post); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	bc.DB.Save(&post)
	return c.JSON(post)
}

// DeletePost deletes a post
func (bc *BlogController) DeletePost(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := bc.DB.Delete(&model.BlogPost{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not delete post"})
	}
	return c.JSON(fiber.Map{"message": "Post deleted"})
}

func slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	var result strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			result.WriteRune(r)
		}
	}
	return result.String()
}
