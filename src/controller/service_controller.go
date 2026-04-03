package controller

import (
	"app/src/model"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ServiceController struct {
	DB *gorm.DB
}

func NewServiceController(db *gorm.DB) *ServiceController {
	return &ServiceController{DB: db}
}

// EnsureDefaults seeds default consulting services if table is empty
func (sc *ServiceController) EnsureDefaults() {
	var count int64
	sc.DB.Model(&model.Service{}).Count(&count)
	if count == 0 {
		defaults := []model.Service{
			{Title: "Strategy Consulting", Icon: "🎯", Description: "Data-driven strategies that align technology with your business goals.", Features: "Market Analysis,Roadmap Planning,KPI Frameworks,Competitive Intelligence", Order: 1, IsActive: true},
			{Title: "Software Development", Icon: "💻", Description: "End-to-end custom software built for scale, speed, and security.", Features: "Web Applications,API Development,Cloud Architecture,DevOps & CI/CD", Order: 2, IsActive: true},
			{Title: "Digital Transformation", Icon: "🚀", Description: "Modernize legacy systems and unlock new digital capabilities.", Features: "Process Automation,Legacy Migration,System Integration,Change Management", Order: 3, IsActive: true},
			{Title: "Data & Analytics", Icon: "📊", Description: "Turn raw data into actionable business intelligence.", Features: "Dashboard Design,Predictive Analytics,Data Pipelines,BI Reporting", Order: 4, IsActive: true},
			{Title: "Cloud Solutions", Icon: "☁️", Description: "Scalable, resilient cloud infrastructure tailored to your needs.", Features: "Cloud Migration,Cost Optimization,Security & Compliance,24/7 Monitoring", Order: 5, IsActive: true},
			{Title: "UX / Product Design", Icon: "✨", Description: "Human-centered design that delights users and drives conversion.", Features: "User Research,Wireframing,Prototyping,Design Systems", Order: 6, IsActive: true},
		}
		sc.DB.Create(&defaults)
	}
}

func (sc *ServiceController) GetServices(c *fiber.Ctx) error {
	sc.EnsureDefaults()
	var services []model.Service
	sc.DB.Where("is_active = ?", true).Order("\"order\" asc").Find(&services)
	return c.JSON(services)
}

func (sc *ServiceController) GetAllServices(c *fiber.Ctx) error {
	var services []model.Service
	sc.DB.Order("\"order\" asc").Find(&services)
	return c.JSON(services)
}

func (sc *ServiceController) AddService(c *fiber.Ctx) error {
	var service model.Service
	if err := c.BodyParser(&service); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if result := sc.DB.Create(&service); result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not create service"})
	}
	return c.JSON(service)
}

func (sc *ServiceController) UpdateService(c *fiber.Ctx) error {
	id := c.Params("id")
	var service model.Service
	if err := sc.DB.First(&service, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Service not found"})
	}
	if err := c.BodyParser(&service); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	sc.DB.Save(&service)
	return c.JSON(service)
}

func (sc *ServiceController) DeleteService(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := sc.DB.Delete(&model.Service{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not delete service"})
	}
	return c.JSON(fiber.Map{"message": "Service deleted"})
}
