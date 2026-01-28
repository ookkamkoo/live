package migrate

import (
	"log"

	"fiber-gorm/database"
	"fiber-gorm/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	// ปิด FK ชั่วคราว (Postgres)
	db.Exec(`DROP TABLE IF EXISTS user_roles CASCADE`)
	db.Exec(`DROP TABLE IF EXISTS role_permissions CASCADE`)

	// ลบตารางหลัก (เรียงจากลูก → แม่)
	if err := db.Migrator().DropTable(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.UserPermission{},
	); err != nil {
		log.Fatal("❌ drop table failed:", err)
	}

	// สร้างใหม่
	if err := db.AutoMigrate(
		&models.Role{},
		&models.Permission{},
		&models.User{},
		&models.UserPermission{},
	); err != nil {
		log.Fatal("❌ migrate failed:", err)
	}

	// seed
	models.SeedRBAC(db)
	models.SeedSuperAdmin(db)

	log.Println("✅ drop & migrate success")
}

func RunMigration(c *fiber.Ctx) error {
	// call migration with db
	Migrate(database.DB)

	return c.JSON(fiber.Map{
		"ok":      true,
		"message": "migration completed",
	})
}
