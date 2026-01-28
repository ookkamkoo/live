package main

import (
	"fiber-gorm/database"
	"fiber-gorm/routes"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env")
	}

	app := fiber.New()

	// ✅ เปิด CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*", // หรือกำหนดเฉพาะ domain
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
	}))

	database.Connect()

	routes.UserRoute(app)

	app.Listen(":3000")
}
