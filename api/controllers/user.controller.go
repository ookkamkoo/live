package controllers

import (
	"errors"
	"fiber-gorm/database"
	"fiber-gorm/models"
	"fiber-gorm/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GET /users
func GetUsers(c *fiber.Ctx) error {
	var users []models.User
	database.DB.Preload("PrimaryRole").Find(&users)

	resp := make([]models.UserResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, models.UserResponse{
			ID:            u.ID,
			Name:          u.Name,
			Username:      u.Username,
			Status:        u.Status,
			PrimaryRoleID: u.PrimaryRoleID,
			PrimaryRole:   u.PrimaryRole,
			CreatedAt:     u.CreatedAt,
			UpdatedAt:     u.UpdatedAt,
			LoginLastAt:   u.LoginLastAt,
			LoginLastIP:   u.LoginLastIP,
		})
	}

	return utils.SuccessResponse(c, resp, "get_users_success")
}

func ChangeStatusAdmin(c *fiber.Ctx) error {
	id := c.Params("id")

	var admin models.User
	if err := database.DB.First(&admin, "id = ?", id).Error; err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "admin_not_found", "")
	}

	// toggle status
	newStatus := "active"
	if admin.Status == "active" {
		newStatus = "suspended"
	}

	if err := database.DB.Model(&admin).
		Update("status", newStatus).Error; err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "update_failed", err.Error())
	}

	return utils.SuccessResponse(c, fiber.Map{
		"id":     admin.ID,
		"status": newStatus,
	}, "change_status_success")
}

// GET /users/:id
func GetUserByID(c *fiber.Ctx) error {
	id := c.Params("id")

	var user models.User
	if err := database.DB.
		Select("id, username, name, status, created_at").
		First(&user, "id = ?", id).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ErrorResponse(
				c,
				fiber.StatusNotFound,
				"user_not_found",
				"",
			)
		}

		return utils.ErrorResponse(
			c,
			fiber.StatusInternalServerError,
			"database_error",
			err.Error(),
		)
	}

	return utils.SuccessResponse(
		c,
		user,
		"get_user_success",
	)
}

// POST /users
func CreateUser(c *fiber.Ctx) error {
	user := new(models.User)

	if err := c.BodyParser(user); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(201).JSON(user)
}

// DELETE /users/:id
func DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := database.DB.Delete(&models.User{}, id).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "user deleted",
	})
}
