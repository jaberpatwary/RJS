package router

import (
	"app/src/handler"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func FrontendRoutes(app *fiber.App) {
	// Serve static assets instead of the whole folder at root
	app.Static("/img", "./frontend/img")
	app.Static("/css", "./frontend/css")
	app.Static("/js", "./frontend/js")
	app.Static("/uploads", "./frontend/uploads")
}

// TemplateRoutes registers SSR template routes — called after DB is ready
func TemplateRoutes(app *fiber.App, db *gorm.DB) {
	ph := handler.NewPageHandler(db)

	// Homepage
	app.Get("/", ph.IndexPage)

	// Blog pages (SSR)
	app.Get("/blog", ph.BlogListPage)
	app.Get("/blog/:slug", ph.BlogSinglePage)

	// Admin + login served as static
	app.Get("/admin", func(c *fiber.Ctx) error {
		return c.SendFile("./frontend/admin.html")
	})
	app.Get("/admin.html", func(c *fiber.Ctx) error {
		return c.SendFile("./frontend/admin.html")
	})
	app.Get("/login", func(c *fiber.Ctx) error {
		return c.SendFile("./frontend/login.html")
	})
	app.Get("/portfolio", func(c *fiber.Ctx) error {
		return c.SendFile("./frontend/index.html")
	})
}
