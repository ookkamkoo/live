package models

import (
	"time"
)

type UserPermission struct {
	ID           uint `gorm:"primaryKey;autoIncrement"`
	UserID       uint `gorm:"not null;uniqueIndex:uid_pid"`
	PermissionID uint `gorm:"not null;uniqueIndex:uid_pid"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
