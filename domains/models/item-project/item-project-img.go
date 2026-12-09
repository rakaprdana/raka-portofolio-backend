package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ItemProjectImage struct {
	ID            uint      `gorm:"primaryKey;autoIncrement"`
	ItemProjectID uint      `gorm:"not null;index"`
	UUID          uuid.UUID `gorm:"type:uuid;not null"`
	FileName      string    `gorm:"type:varchar(255);not null"`
	MimeType      string    `gorm:"type:varchar(100);not null"`
	Size          int64     `gorm:"not null"`
	Date          []byte    `gorm:"not null"`
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
	DeletedAt     *gorm.DeletedAt
	IsDeleted     bool `gorm:"type:bool"`

	ItemProject *ItemProject `gorm:"foreignKey:ItemProjectID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
