package middleware

import (
	"errors"
	"fiber-gorm/utils"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuth() fiber.Handler {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// ถ้าไม่อยากให้ panic ก็ return middleware ที่บอกว่า server misconfig
		secret = "CHANGE_ME"
	}

	secretBytes := []byte(secret)

	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if strings.TrimSpace(authHeader) == "" {
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized", "missing Authorization header")
		}

		parts := strings.Fields(authHeader) // ปลอดภัยกว่า Split(" ")
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized", "invalid Authorization format (Bearer <token>)")
		}

		tokenStr := parts[1]
		if tokenStr == "" {
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized", "missing token")
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			// ✅ บล็อก alg แปลก ๆ
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return secretBytes, nil
		})

		if err != nil || token == nil || !token.Valid {
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized", "invalid or expired token")
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized", "invalid token claims")
		}

		// ✅ ดึง sub
		sub, ok := claims["sub"]
		if !ok {
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized", "token missing sub")
		}

		// ✅ ดึง role
		role, _ := claims["role"].(string) // role อาจไม่มีได้

		// ✅ แปลง user_id ให้เป็น uint (jwt มักเป็น float64)
		var userID uint
		switch v := sub.(type) {
		case float64:
			userID = uint(v)
		case int:
			userID = uint(v)
		case string:
			// ถ้า sub เป็น string และคุณอยากรองรับ ให้ parse เพิ่มเอง
			// ตอนนี้ไม่ parse เพื่อไม่เสี่ยงผิด format
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized", "sub must be numeric")
		default:
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized", "invalid sub type")
		}

		c.Locals("user_id", userID)
		c.Locals("role", role)

		return c.Next()
	}
}
