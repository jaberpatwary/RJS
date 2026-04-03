package router

import (
	"app/src/controller"
	"app/src/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func BlogRoutes(app *fiber.App, db *gorm.DB) {
	bc := controller.NewBlogController(db)

	api := app.Group("/api")

	// Public
	api.Get("/blog", bc.GetPosts)
	api.Get("/blog/:slug", bc.GetPostBySlug)

	// Protected (admin)
	protected := api.Group("/", middleware.JwtConfig())
	protected.Get("/blog/admin/all", bc.GetAllPosts)
	protected.Post("/blog", bc.AddPost)
	protected.Put("/blog/:id", bc.UpdatePost)
	protected.Delete("/blog/:id", bc.DeletePost)
}
