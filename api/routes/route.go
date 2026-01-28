package routes

import (
	"fiber-gorm/controllers"
	"fiber-gorm/database"
	"fiber-gorm/middleware"
	"fiber-gorm/migrate"

	"github.com/gofiber/fiber/v2"
)

func UserRoute(app *fiber.App) {
	// user := app.Group("/users")

	// user.Get("/", controllers.GetUsers)
	// user.Get("/:id", controllers.GetUserByID)
	// user.Post("/", controllers.CreateUser)
	// user.Delete("/:id", controllers.DeleteUser)
	app.Get("/migration", migrate.RunMigration)

	authCtl := controllers.NewAuthController(database.DB)
	auth := app.Group("/api/v1/auth")
	auth.Post("/login", authCtl.Login)

	users := app.Group("/api/v1/admins")
	users.Get("/", middleware.JWTAuth(), controllers.GetUsers)
	users.Get("/status/:id", middleware.JWTAuth(), controllers.ChangeStatusAdmin)
}
