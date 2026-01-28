package models

import (
	"log"
	"time"

	"gorm.io/gorm"
)

type Role struct {
	ID   uint   `gorm:"primaryKey;autoIncrement"`
	Code string `gorm:"type:varchar(50);uniqueIndex;not null"` // admin, staff, user
	Name string `gorm:"type:varchar(100);not null"`

	Permissions []Permission `gorm:"many2many:role_permissions;"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func SeedRBAC(db *gorm.DB) {
	// 1) create permissions (ปรับรายการได้ตามระบบคุณ)
	perms := []Permission{
		{Code: "user.read", Name: "Read users"},
		{Code: "user.create", Name: "Create user"},
		{Code: "user.update", Name: "Update user"},
		{Code: "user.delete", Name: "Delete user"},

		{Code: "role.read", Name: "Read roles"},
		{Code: "role.create", Name: "Create role"},
		{Code: "role.update", Name: "Update role"},
		{Code: "role.delete", Name: "Delete role"},

		{Code: "permission.read", Name: "Read permissions"},
		{Code: "report.view", Name: "View reports"},
	}

	for _, p := range perms {
		// FirstOrCreate ต้องใช้เงื่อนไขที่ unique เช่น Code
		db.FirstOrCreate(&Permission{}, Permission{Code: p.Code, Name: p.Name})
	}

	// 2) create role superadmin
	role := Role{Code: "superadmin", Name: "Super Admin"}
	db.FirstOrCreate(&role, Role{Code: role.Code})

	// 3) attach ALL permissions to superadmin
	var allPerms []Permission
	if err := db.Find(&allPerms).Error; err != nil {
		log.Println("⚠️ cannot load permissions:", err)
		return
	}
	// Replace เพื่อให้แน่ใจว่า role นี้มีครบทุกอัน (idempotent)
	if err := db.Model(&role).Association("Permissions").Replace(&allPerms); err != nil {
		log.Println("⚠️ cannot attach permissions to superadmin:", err)
		return
	}

	log.Println("✅ seed RBAC done")
}
