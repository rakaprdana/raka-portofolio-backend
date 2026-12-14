package repositories

import (
	"context"
	"errors"
	"fmt"
	commErr "raka-portofolio-backend/common/errors"
	constErr "raka-portofolio-backend/constants/errors"
	"raka-portofolio-backend/domains/dto"
	models "raka-portofolio-backend/domains/models/item-project"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type ItemProjectRepository struct {
	db *gorm.DB
}

type IItemProjectRepo interface {
	FindAllWithPagination(context.Context, *dto.ItemProjectRequestParam) ([]models.ItemProject, int64, error)
	FindByUUID(context.Context, string) (*models.ItemProject, error)
	Create(context.Context, *models.ItemProject) (*models.ItemProject, error)
	Update(context.Context, string, *models.ItemProject) (*models.ItemProject, error)
	Delete(context.Context, string) error

	CreateImage(context.Context, *models.ItemProjectImage) (*models.ItemProjectImage, error)
	FindImageByUUID(context.Context, string) (*models.ItemProjectImage, error)
	UpdateImages(context.Context, uint, []string) error
}

func NewItemProjecRepo(db *gorm.DB) IItemProjectRepo {
	return &ItemProjectRepository{
		db: db,
	}
}

func (i *ItemProjectRepository) FindAllWithPagination(
	ctx context.Context,
	param *dto.ItemProjectRequestParam,
) (
	[]models.ItemProject,
	int64,
	error,
) {
	var (
		itemProjects []models.ItemProject
		sort         string
		total        int64
	)

	order := "desc"
	if param.SortOrder != nil && *param.SortOrder != "" {
		order = *param.SortOrder
	}
	if param.SortColumn != nil && *param.SortColumn != "" {
		sort = fmt.Sprintf("%s %s", *param.SortColumn, order)
	} else {
		sort = "created_at desc"
	}

	limit := param.Limit
	offset := (param.Page - 1) * limit
	err := i.db.
		WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order(sort).
		Find(&itemProjects).Error

	if err != nil {
		return nil, 0, commErr.WrapError(constErr.ErrSQLError)
	}

	err = i.db.
		WithContext(ctx).
		Model(&models.ItemProject{}).
		Count(&total).Error
	if err != nil {
		return nil, 0, commErr.WrapError(constErr.ErrSQLError)
	}

	return itemProjects, total, nil
}

func (i *ItemProjectRepository) FindByUUID(
	ctx context.Context,
	uuid string,
) (
	*models.ItemProject,
	error,
) {
	var itemProject models.ItemProject

	err := i.db.
		WithContext(ctx).
		Where("uuid = ?", uuid).
		First(&itemProject).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commErr.WrapError(constErr.ErrProjectNotFound)
		}
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &itemProject, nil

}

func (i *ItemProjectRepository) Create(
	ctx context.Context,
	req *models.ItemProject,
) (
	*models.ItemProject,
	error,
) {
	itemProject := models.ItemProject{
		UUID:        uuid.New(),
		Name:        req.Name,
		Link:        req.Link,
		Description: req.Description,
		Images:      req.Images,
	}

	err := i.db.
		WithContext(ctx).
		Create(&itemProject).Error
	if err != nil {
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &itemProject, nil
}

func (i *ItemProjectRepository) Update(
	ctx context.Context,
	uuid string,
	req *models.ItemProject,
) (
	*models.ItemProject,
	error,
) {
	now := time.Now()
	itemProject := models.ItemProject{
		Name:        req.Name,
		Link:        req.Link,
		Description: req.Description,
		Images:      req.Images,
		UpdatedAt:   &now,
	}

	err := i.db.
		WithContext(ctx).
		Where("uuid =?", uuid).
		Updates(&itemProject).Error
	if err != nil {
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &itemProject, nil
}

func (i *ItemProjectRepository) Delete(ctx context.Context, uuid string) error {
	req := &models.ItemProject{}
	now := time.Now()
	err := i.db.
		WithContext(ctx).
		Model(req).
		Where("uuid =?", uuid).
		Updates(map[string]interface{}{
			"is_deleted": true,
			"deleted_at": now,
		}).Error
	if err != nil {
		return commErr.WrapError(constErr.ErrSQLError)
	}

	return nil
}

func (i *ItemProjectRepository) CreateImage(
	ctx context.Context,
	img *models.ItemProjectImage,
) (
	*models.ItemProjectImage, error,
) {
	if img.UUID == uuid.Nil {
		img.UUID = uuid.New()
	}

	if err := i.db.WithContext(ctx).Create(img).Error; err != nil {
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}
	return img, nil
}

func (i *ItemProjectRepository) FindImageByUUID(
	ctx context.Context,
	uuid string,
) (
	*models.ItemProjectImage, error,
) {
	var img models.ItemProjectImage
	err := i.db.
		WithContext(ctx).
		Where("uuid =?", uuid).
		First(&img).
		Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commErr.WrapError(constErr.ErrProjectNotFound)
		}
		return nil, commErr.WrapError(constErr.ErrSQLError)

	}

	return &img, nil
}

func (i *ItemProjectRepository) UpdateImages(
	ctx context.Context,
	id uint,
	images []string,
) error {
	err := i.db.
		WithContext(ctx).
		Model(&models.ItemProjectImage{}).
		Where("id =?", id).
		Update("images", pq.StringArray(images)).
		Error
	if err != nil {
		return commErr.WrapError(constErr.ErrProjectNotFound)
	}

	return nil
}
