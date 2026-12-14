package services

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"raka-portofolio-backend/common/utils"
	constErr "raka-portofolio-backend/constants/errors"
	"raka-portofolio-backend/domains/dto"
	models "raka-portofolio-backend/domains/models/item-project"
	repositories "raka-portofolio-backend/repositories"
	"time"

	"github.com/google/uuid"
)

type ItemProjectService struct {
	repositories repositories.IRepositoryRegistry
}

type IItemProjectService interface {
	GetAllWithPagination(context.Context, *dto.ItemProjectRequestParam) (*utils.PaginationResult, error)
	GetByUUID(context.Context, string) (*dto.ItemProjectResponse, error)
	Create(context.Context, *dto.ItemProjectRequest) (*dto.ItemProjectResponse, error)
	Update(context.Context, string, *dto.UpdateItemProject) (*dto.ItemProjectResponse, error)
	Delete(context.Context, string) error
}

func NewItemProjecService(repositories repositories.IRepositoryRegistry) IItemProjectService {
	return &ItemProjectService{
		repositories: repositories,
	}
}
func (i *ItemProjectService) validateUpload(images []multipart.FileHeader) error {
	if images == nil || len(images) == 0 {
		return constErr.ErrInvalidUploadFile
	}

	for _, img := range images {
		if img.Size > 5*1024*1024 {
			return constErr.ErrSizeTooBig
		}
	}
	return nil
}

func (i *ItemProjectService) processAndUploadImage(
	ctx context.Context,
	repo repositories.IRepositoryRegistry,
	image multipart.FileHeader,
	itemProjectID uint,
) (string, error) {
	file, err := image.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	buffer := new(bytes.Buffer)
	_, err = io.Copy(buffer, file)
	if err != nil {
		return "", err
	}

	data := buffer.Bytes()
	mimetype := http.DetectContentType(data)

	if mimetype != "image/jpeg" && mimetype != "image/png" && mimetype != "image/webp" {
		return "", constErr.ErrInvalidUploadFile
	}

	ext := path.Ext(image.Filename)
	fileName := fmt.Sprintf("&+%d-%s%s", time.Now().UnixNano(), uuid.NewString(), ext)

	savedImg, err := repo.GetItemProject().CreateImage(ctx, &models.ItemProjectImage{
		ItemProjectID: itemProjectID,
		UUID:          uuid.New(),
		FileName:      fileName,
		MimeType:      mimetype,
		Size:          int64(len(data)),
		Data:          data,
	})

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("/api/v1/item-project/images/%s", savedImg.UUID.String()), nil
}

func (i *ItemProjectService) uploadImage(
	ctx context.Context,
	repo repositories.IRepositoryRegistry,
	images []multipart.FileHeader,
	itemProjectID uint,
) ([]string, error) {
	err := i.validateUpload(images)
	if err != nil {
		return nil, err
	}

	urls := make([]string, 0, len(images))
	for _, img := range images {
		url, err := i.processAndUploadImage(ctx, repo, img, itemProjectID)
		if err != nil {
			return nil, err
		}
		urls = append(urls, url)
	}

	return urls, nil
}

func (i *ItemProjectService) GetAllWithPagination(ctx context.Context, param *dto.ItemProjectRequestParam) (*utils.PaginationResult, error) {
	itemProjects, total, err := i.repositories.GetItemProject().FindAllWithPagination(ctx, param)
	if err != nil {
		return nil, err
	}

	itemProjectResult := make([]dto.ItemProjectResponse, 0, len(itemProjects))
	for _, item := range itemProjects {
		itemProjectResult = append(itemProjectResult, dto.ItemProjectResponse{
			UUID:        item.UUID,
			Name:        item.Name,
			Link:        *item.Link,
			Description: item.Description,
			Images:      item.Images,
			CreatedAtAt: item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
			DeletedAt:   item.DeletedAt,
			IsDeleted:   item.IsDeleted,
		})
	}

	paginationResult := &utils.PaginationParam{
		Count: int(total),
		Page:  param.Page,
		Limit: param.Limit,
		Data:  itemProjectResult,
	}

	res := utils.GenaratePagination(*paginationResult)
	return &res, nil
}

func (i *ItemProjectService) GetByUUID(ctx context.Context, uuid string) (*dto.ItemProjectResponse, error) {
	itemProject, err := i.repositories.GetItemProject().FindByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}

	itemProjectResult := dto.ItemProjectResponse{
		UUID:        itemProject.UUID,
		Name:        itemProject.Name,
		Link:        *itemProject.Link,
		Description: itemProject.Description,
		Images:      itemProject.Images,
		CreatedAtAt: itemProject.CreatedAt,
		UpdatedAt:   itemProject.UpdatedAt,
		DeletedAt:   itemProject.DeletedAt,
		IsDeleted:   itemProject.IsDeleted,
	}

	return &itemProjectResult, nil
}

func (i *ItemProjectService) Create(ctx context.Context, req *dto.ItemProjectRequest) (*dto.ItemProjectResponse, error) {
	if err := i.validateUpload(req.Images); err != nil {
		return nil, err
	}

	var (
		itemProject *models.ItemProject
		imageUrls   []string
	)

	err := i.repositories.Transaction(ctx, func(txRepo repositories.IRepositoryRegistry) error {
		var err error
		itemProject, err = txRepo.GetItemProject().Create(ctx, &models.ItemProject{
			Name:        req.Name,
			Link:        &req.Link,
			Description: req.Description,
		})
		if err != nil {
			return err
		}

		imageUrls, err = i.uploadImage(ctx, txRepo, req.Images, itemProject.ID)
		if err != nil {
			return err
		}

		if err := txRepo.GetItemProject().UpdateImages(ctx, itemProject.ID, imageUrls); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	result := &dto.ItemProjectResponse{
		UUID:        itemProject.UUID,
		Name:        itemProject.Name,
		Link:        *itemProject.Link,
		Description: itemProject.Description,
		Images:      itemProject.Images,
		CreatedAtAt: itemProject.CreatedAt,
		UpdatedAt:   itemProject.UpdatedAt,
		DeletedAt:   itemProject.DeletedAt,
	}

	return result, nil
}

func (i *ItemProjectService) Update(ctx context.Context, uuidParam string, req *dto.UpdateItemProject) (*dto.ItemProjectResponse, error) {
	var (
		itemProject *models.ItemProject
		imageUrl    []string
	)

	err := i.repositories.Transaction(ctx, func(txRepo repositories.IRepositoryRegistry) error {
		var err error

		itemProject, err = txRepo.GetItemProject().FindByUUID(ctx, uuidParam)
		if err != nil {
			return err
		}
		if len(req.Images) == 0 {
			imageUrl = itemProject.Images
		} else {
			imageUrl, err = i.uploadImage(ctx, txRepo, req.Images, itemProject.ID)
			if err != nil {
				return err
			}
		}

		_, err = txRepo.GetItemProject().Update(ctx, uuidParam, &models.ItemProject{
			Name:        itemProject.Name,
			Link:        itemProject.Link,
			Description: itemProject.Description,
			Images:      imageUrl,
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	uuidParsed, _ := uuid.Parse(uuidParam)
	result := &dto.ItemProjectResponse{
		UUID:        uuidParsed,
		Name:        itemProject.Name,
		Link:        *itemProject.Link,
		Description: itemProject.Description,
		Images:      imageUrl,
		CreatedAtAt: itemProject.CreatedAt,
		UpdatedAt:   itemProject.UpdatedAt,
		DeletedAt:   itemProject.DeletedAt,
	}
	return result, nil
}
func (i *ItemProjectService) Delete(ctx context.Context, uuid string) error {
	_, err := i.repositories.GetItemProject().FindByUUID(ctx, uuid)
	if err != nil {
		return err
	}
	if err = i.repositories.GetItemProject().Delete(ctx, uuid); err != nil {
		return err
	}
	return nil
}
