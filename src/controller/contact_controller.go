package controller

import (
	"app/src/model"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ContactController struct {
	DB *gorm.DB
}

func NewContactController(db *gorm.DB) *ContactController {
	return &ContactController{DB: db}
}

// SubmitContact saves a contact form submission (public)
func (cc *ContactController) SubmitContact(c *fiber.Ctx) error {
	var msg model.ContactMessage
	if err := c.BodyParser(&msg); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if msg.Name == "" || msg.Email == "" || msg.Message == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Name, email, and message are required"})
	}
	msg.IsRead = false
	if result := cc.DB.Create(&msg); result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not save your message"})
	}
	return c.JSON(fiber.Map{"message": "Thank you! We'll be in touch shortly."})
}

// GetMessages returns all messages (protected – admin)
func (cc *ContactController) GetMessages(c *fiber.Ctx) error {
	var messages []model.ContactMessage
	cc.DB.Order("id desc").Find(&messages)
	return c.JSON(messages)
}

// MarkRead marks a message as read (protected)
func (cc *ContactController) MarkRead(c *fiber.Ctx) error {
	id := c.Params("id")
	var msg model.ContactMessage
	if err := cc.DB.First(&msg, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Message not found"})
	}
	msg.IsRead = true
	cc.DB.Save(&msg)
	return c.JSON(msg)
}

// DeleteMessage deletes a contact message (protected)
func (cc *ContactController) DeleteMessage(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := cc.DB.Delete(&model.ContactMessage{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not delete message"})
	}
	return c.JSON(fiber.Map{"message": "Message deleted"})
}
