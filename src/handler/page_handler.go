package handler

import (
	"app/src/model"
	"bytes"
	"html/template"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// PageData holds data passed to all templates
type PageData struct {
	Title        string
	Profile      *model.Profile
	Posts        []model.BlogPost
	Post         *model.BlogPost
	Nav          []model.NavItem
	Services     []model.Service
	Projects     []model.Project
	Testimonials []model.Testimonial
	ExtraData    map[string]interface{}
}

// PageHandler renders HTML templates with data from DB
type PageHandler struct {
	DB *gorm.DB
}

func NewPageHandler(db *gorm.DB) *PageHandler {
	return &PageHandler{DB: db}
}

// render parses and executes templates, writing to fiber response
func (ph *PageHandler) render(c *fiber.Ctx, page string, data PageData) error {
	baseFile := filepath.Join("frontend", "templates", "base.html")
	pageFile := filepath.Join("frontend", "templates", page)

	tmpl, err := template.ParseFiles(baseFile, pageFile)
	if err != nil {
		return c.Status(500).SendString("Template error: " + err.Error())
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base", data); err != nil {
		return c.Status(500).SendString("Render error: " + err.Error())
	}

	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Send(buf.Bytes())
}

// getProfile fetches profile or returns default
func (ph *PageHandler) getProfile() *model.Profile {
	var p model.Profile
	if ph.DB.First(&p).Error != nil {
		return &model.Profile{Name: "RJS Consulting", Headline: "IT Consulting & Solutions"}
	}
	return &p
}

// getNav fetches nav items
func (ph *PageHandler) getNav() []model.NavItem {
	var items []model.NavItem
	ph.DB.Order("\"order\" asc").Find(&items)
	return items
}

// IndexPage → /
func (ph *PageHandler) IndexPage(c *fiber.Ctx) error {
	var services []model.Service
	var projects []model.Project
	var testimonials []model.Testimonial
	var blogposts []model.BlogPost

	ph.DB.Where("is_active = ?", true).Order("\"order\" asc").Find(&services)
	ph.DB.Order("\"order\" asc").Limit(3).Find(&projects)
	ph.DB.Where("is_active = ?", true).Order("\"order\" asc").Find(&testimonials)
	ph.DB.Where("published = ?", true).Order("\"order\" asc, id desc").Limit(3).Find(&blogposts)

	return ph.render(c, "index.html", PageData{
		Title:        "RJS Consulting – Modern IT Solutions",
		Profile:      ph.getProfile(),
		Nav:          ph.getNav(),
		Services:     services,
		Projects:     projects,
		Testimonials: testimonials,
		Posts:        blogposts,
	})
}

// BlogListPage → /blog
func (ph *PageHandler) BlogListPage(c *fiber.Ctx) error {
	var posts []model.BlogPost
	ph.DB.Where("published = ?", true).Order("\"order\" asc, id desc").Find(&posts)

	return ph.render(c, "blog.html", PageData{
		Title:   "Blog – RJS Consulting",
		Profile: ph.getProfile(),
		Nav:     ph.getNav(),
		Posts:   posts,
	})
}

// BlogSinglePage → /blog/:slug
func (ph *PageHandler) BlogSinglePage(c *fiber.Ctx) error {
	slug := c.Params("slug")
	var post model.BlogPost
	if err := ph.DB.Where("slug = ? AND published = ?", slug, true).First(&post).Error; err != nil {
		return c.Status(404).SendString("Post not found")
	}
	return ph.render(c, "blog-single.html", PageData{
		Title:   post.Title + " – RJS Consulting",
		Profile: ph.getProfile(),
		Nav:     ph.getNav(),
		Post:    &post,
	})
}
