package models

import (
	"time"
)

type Permission struct {
	ID   uint   `gorm:"primaryKey;autoIncrement"`
	Code string `gorm:"type:varchar(100);uniqueIndex;not null"` // user.read, user.create, report.view
	Name string `gorm:"type:varchar(150);not null"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
