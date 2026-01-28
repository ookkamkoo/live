package controllers

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"fiber-gorm/models"
	"fiber-gorm/utils"
)

type AuthController struct {
	DB *gorm.DB
}

func NewAuthController(db *gorm.DB) *AuthController {
	return &AuthController{DB: db}
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (ctl *AuthController) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "invalid_request", "body_parse_failed")
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)

	if req.Username == "" || req.Password == "" {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "username_and_password_required", "")
	}

	var user models.User
	err := ctl.DB.Where("username = ?", req.Username).First(&user).Error
	if err != nil {
		// ไม่บอกผู้ใช้ว่าผิดตรงไหน เพื่อกัน username enumeration
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "invalid_username_or_password", "")
		}
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "database_error", "query_user_failed")
	}

	// check status
	if strings.ToLower(strings.TrimSpace(user.Status)) != "active" {
		return utils.ErrorResponse(c, fiber.StatusForbidden, "user_not_active", "")
	}

	// check password (Password ต้องเป็น bcrypt hash)
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return utils.ErrorResponse(c, fiber.StatusUnauthorized, "invalid_username_or_password", "")
	}

	// update last login (ไม่ทำให้ login fail ถ้าบันทึกไม่ได้)
	now := time.Now()
	if err := ctl.DB.Model(&user).Updates(map[string]any{
		"login_last_at": now,
		"login_last_ip": c.IP(),
	}).Error; err != nil {
		// จะ log ก็ทำใน logger ของคุณ แต่อย่าส่ง detail กลับไปที่ client
		// _ = err
	}

	// generate token
	token, err := utils.GenerateJWT(user)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "cannot_generate_token", "jwt_sign_failed")
	}

	// response (อย่าส่ง password กลับ)
	return utils.SuccessResponse(c, fiber.Map{
		"token": token,
		"user": fiber.Map{
			"id":       user.ID,
			"username": user.Username,
			"name":     user.Name,
			"status":   user.Status,
		},
	}, "login_success")
}
