package router

import (
	"app/src/controller"
	"app/src/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func TestimonialRoutes(app *fiber.App, db *gorm.DB) {
	tc := controller.NewTestimonialController(db)

	api := app.Group("/api")

	// Public
	api.Get("/testimonials", tc.GetTestimonials)

	// Protected (admin)
	protected := api.Group("/", middleware.JwtConfig())
	protected.Get("/testimonials/all", tc.GetAllTestimonials)
	protected.Post("/testimonials", tc.AddTestimonial)
	protected.Put("/testimonials/:id", tc.UpdateTestimonial)
	protected.Delete("/testimonials/:id", tc.DeleteTestimonial)
}
