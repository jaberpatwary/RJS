package router

import (
	"app/src/controller"
	"app/src/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func ContactRoutes(app *fiber.App, db *gorm.DB) {
	cc := controller.NewContactController(db)

	api := app.Group("/api")

	// Public – submit contact form
	api.Post("/contact", cc.SubmitContact)

	// Protected – admin message management
	protected := api.Group("/", middleware.JwtConfig())
	protected.Get("/contact", cc.GetMessages)
	protected.Patch("/contact/:id/read", cc.MarkRead)
	protected.Delete("/contact/:id", cc.DeleteMessage)
}
