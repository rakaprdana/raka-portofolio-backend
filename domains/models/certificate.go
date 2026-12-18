package models

import (
	"github.com/google/uuid"
)

type Certificate struct {
	ID              uint      `gorm:"primaryKey;autoIncrement"`
	UUID            uuid.UUID `gorm:"type:uuid;not null"`
	CertificateName string    `gorm:"type:varchar(100);not null"`
	Publisher       string    `gorm:"type:varchar(100);not null"`
	IDCredential    *string   `gorm:"type:varchar(150)"`
	Description     string    `gorm:"type:varchar(255);not null"`
}
