package models

import (
	"fmt"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model

	Name     string `gorm:"type:varchar(100)"`
	Username string `gorm:"type:varchar(50);uniqueIndex;not null"`
	Password string `gorm:"type:varchar(255);not null"`
	Status   string `gorm:"type:varchar(20);default:'active'"`

	PrimaryRoleID uint `gorm:"not null;index"`
	PrimaryRole   Role `gorm:"foreignKey:PrimaryRoleID;references:ID"`

	LoginLastAt *time.Time `gorm:"default:null"`
	LoginLastIP string     `gorm:"type:varchar(45)"`
}

type UserResponse struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Status   string `json:"status"`

	PrimaryRoleID uint `json:"primary_role_id"`
	PrimaryRole   Role `json:"primary_role"`

	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	LoginLastAt *time.Time `json:"login_last_at"`
	LoginLastIP string     `json:"login_last_ip"`
}

func SeedSuperAdmin(db *gorm.DB) {
	username := "superAdmin"
	password := "1234"

	// หา role superadmin
	var superRole Role
	if err := db.Preload("Permissions").
		Where("code = ?", "superadmin").
		First(&superRole).Error; err != nil {
		log.Println("⚠️ superadmin role not found, call SeedRBAC first")
		return
	}

	fmt.Println(superRole.Permissions)

	// ดึง permission ทั้งหมด
	var perms []Permission
	if err := db.Find(&perms).Error; err != nil {
		log.Fatal("❌ load permissions failed:", err)
	}

	// หา user
	var user User
	if err := db.Where("username = ?", username).First(&user).Error; err == nil {
		// ensure primary role
		if user.PrimaryRoleID != superRole.ID {
			if err := db.Model(&user).Update("primary_role_id", superRole.ID).Error; err != nil {
				log.Fatal("❌ update superadmin role failed:", err)
			}
		}

		// ✅ ensure user_permissions (append แบบไม่ซ้ำด้วย FirstOrCreate ผ่าน join model)
		for _, p := range perms {
			up := UserPermission{UserID: user.ID, PermissionID: p.ID}
			if err := db.FirstOrCreate(&up, up).Error; err != nil {
				log.Fatal("❌ create user_permission failed:", err)
			}
		}

		log.Println("ℹ️ superadmin already exists (primary role + permissions ensured)")
		return
	}

	// hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		log.Fatal("❌ hash password failed:", err)
	}

	// สร้าง user
	user = User{
		Username:      username,
		Password:      string(hash),
		Name:          "Super Admin",
		Status:        "active",
		PrimaryRoleID: superRole.ID,
	}

	if err := db.Create(&user).Error; err != nil {
		log.Fatal("❌ create superadmin failed:", err)
	}

	// ✅ สร้าง user_permissions หลังสร้าง user (ตอนนี้ user.ID มีค่าแล้ว)
	for _, p := range perms {
		up := UserPermission{UserID: user.ID, PermissionID: p.ID}
		if err := db.FirstOrCreate(&up, up).Error; err != nil {
			log.Fatal("❌ create user_permission failed:", err)
		}
	}

	log.Println("✅ superadmin created + user_permissions added")
}
