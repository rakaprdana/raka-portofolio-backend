package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"`
	UUID      uuid.UUID `gorm:"type:uuid;not null"`
	Name      string    `gorm:"type:varchar(100);not null"`
	Username  string    `gorm:"type:varchar(100);not null"`
	Password  string    `gorm:"type:varchar(100);not null"`
	CreatedAt *time.Time
	Updated   *time.Time
}
