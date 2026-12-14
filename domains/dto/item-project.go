package dto

import (
	"mime/multipart"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ItemProjectRequest struct {
	Name        string                 `form:"name" validate:"required"`
	Link        string                 `form:"link"`
	Description string                 `form:"description" validate:"required"`
	Images      []multipart.FileHeader `form:"images"`
}

type UpdateItemProject struct {
	UUID        string                 `form:"uuid"`
	Name        string                 `form:"name" validate:"required"`
	Link        string                 `form:"link"`
	Description string                 `form:"description" validate:"required"`
	Images      []multipart.FileHeader `form:"images"`
}

type ItemProjectResponse struct {
	UUID        uuid.UUID              `json:"uuid"`
	Name        string                 `json:"name" validate:"required"`
	Link        string                 `json:"link"`
	Description string                 `json:"description" validate:"required"`
	Images      []multipart.FileHeader `json:"images"`
	CreatedAtAt *time.Time             `json:"created_at"`
	UpdatedAt   *time.Time             `json:"updated_at"`
	DeletedAt   *gorm.DeletedAt        `json:"deleted_at"`
	IsDeleted   bool                   `json:"is_deleted"`
}

type ItemProjectDetailResponse struct {
	Name        string                 `json:"name" validate:"required"`
	Link        string                 `json:"link"`
	Description string                 `json:"description" validate:"required"`
	Images      []multipart.FileHeader `json:"images"`
	CreatedAtAt *time.Time             `json:"created_at"`
	UpdatedAt   *time.Time             `json:"updated_at"`
	DeletedAt   *gorm.DeletedAt        `json:"deleted_at"`
	IsDeleted   bool                   `json:"is_deleted"`
}

//Pagination

type ItemProjectRequestParam struct {
	Page       int     `form:"page" validate:"required"`
	Limit      int     `form:"limit" validate:"required"`
	SortColumn *string `form:"sortColumn"`
	SortOrder  *string `form:"sortOrder"`
}
