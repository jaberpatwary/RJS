package router

import (
	"app/src/controller"
	"app/src/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func ServiceRoutes(app *fiber.App, db *gorm.DB) {
	sc := controller.NewServiceController(db)

	api := app.Group("/api")

	// Public
	api.Get("/services", sc.GetServices)

	// Protected (admin)
	protected := api.Group("/", middleware.JwtConfig())
	protected.Get("/services/all", sc.GetAllServices)
	protected.Post("/services", sc.AddService)
	protected.Put("/services/:id", sc.UpdateService)
	protected.Delete("/services/:id", sc.DeleteService)
}
