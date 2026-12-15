package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type ItemProject struct {
	ID          uint           `gorm:"primaryKet;autoIncrement"`
	UUID        uuid.UUID      `gorm:"type:uuid;not null"`
	Name        string         `gorm:"type:varchar(100);not null"`
	Link        *string        `gorm:"type:varchar(200)"`
	Description string         `gorm:"type:text;not null"`
	Images      pq.StringArray `gorm:"type:text[]"`
	CreatedAt   *time.Time     `gorm:"autoCreateTime"`
	UpdatedAt   *time.Time
	DeletedAt   *gorm.DeletedAt
	IsDeleted   bool `gorm:"type:bool"`

	ItemProjectImage []ItemProjectImage `gorm:"foreignKey:ItemProjectID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
