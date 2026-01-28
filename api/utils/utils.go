package utils

import (
	"fiber-gorm/models"
	"net/http"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("CHANGE_ME_SECRET")

func GenerateJWT(user models.User) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "CHANGE_ME"
	}

	claims := jwt.MapClaims{
		"sub":      user.ID,               // ✅ sub เป็นตัวเลข (uint)
		"role":     user.PrimaryRole.Name, // ✅ หรือ user.Role / user.RoleName ตามโครงสร้างจริงของคุณ
		"username": user.Username,
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(24 * time.Hour).Unix(), // ✅ อายุ token
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ErrorResponse(c *fiber.Ctx, status int, message, errorMsg string) error {
	return c.Status(status).JSON(fiber.Map{
		"status":  "error",
		"message": message,
		"error":   errorMsg,
		"time":    time.Now().Format("2006-01-02 15:04:05"),
	})
}

func SuccessResponse(c *fiber.Ctx, data interface{}, message string) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": message,
		"data":    data,
		"time":    time.Now().Format("2006-01-02 15:04:05"),
	})
}
