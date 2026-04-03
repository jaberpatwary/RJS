package controller

import (
	"app/src/model"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type TestimonialController struct {
	DB *gorm.DB
}

func NewTestimonialController(db *gorm.DB) *TestimonialController {
	return &TestimonialController{DB: db}
}

// EnsureDefaults seeds default testimonials if table is empty
func (tc *TestimonialController) EnsureDefaults() {
	var count int64
	tc.DB.Model(&model.Testimonial{}).Count(&count)
	if count == 0 {
		defaults := []model.Testimonial{
			{ClientName: "Sarah Mitchell", Role: "CTO", Company: "NovaTech Solutions", Quote: "RJS Consulting transformed our entire technology stack in under 6 months. Their strategic approach and technical depth are unmatched. We've seen 40% improvement in system performance.", Rating: 5, Order: 1, IsActive: true},
			{ClientName: "James Okafor", Role: "VP of Operations", Company: "Meridian Finance", Quote: "The data analytics platform they built gives us real-time visibility we never had before. Decisions that used to take days now happen instantly. Exceptional team.", Rating: 5, Order: 2, IsActive: true},
			{ClientName: "Lena Hoffmann", Role: "CEO", Company: "PulseCommerce", Quote: "From strategy to delivery, RJS was a true partner. They understood our business goals first, then designed a scalable solution that grew with us. Highly recommended.", Rating: 5, Order: 3, IsActive: true},
		}
		tc.DB.Create(&defaults)
	}
}

func (tc *TestimonialController) GetTestimonials(c *fiber.Ctx) error {
	tc.EnsureDefaults()
	var testimonials []model.Testimonial
	tc.DB.Where("is_active = ?", true).Order("\"order\" asc").Find(&testimonials)
	return c.JSON(testimonials)
}

func (tc *TestimonialController) GetAllTestimonials(c *fiber.Ctx) error {
	var testimonials []model.Testimonial
	tc.DB.Order("\"order\" asc").Find(&testimonials)
	return c.JSON(testimonials)
}

func (tc *TestimonialController) AddTestimonial(c *fiber.Ctx) error {
	var t model.Testimonial
	if err := c.BodyParser(&t); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if result := tc.DB.Create(&t); result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not create testimonial"})
	}
	return c.JSON(t)
}

func (tc *TestimonialController) UpdateTestimonial(c *fiber.Ctx) error {
	id := c.Params("id")
	var t model.Testimonial
	if err := tc.DB.First(&t, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Testimonial not found"})
	}
	if err := c.BodyParser(&t); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	tc.DB.Save(&t)
	return c.JSON(t)
}

func (tc *TestimonialController) DeleteTestimonial(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := tc.DB.Delete(&model.Testimonial{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not delete testimonial"})
	}
	return c.JSON(fiber.Map{"message": "Testimonial deleted"})
}
