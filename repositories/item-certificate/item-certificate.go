package repositories

import (
	"context"
	"errors"
	commErr "raka-portofolio-backend/common/errors"
	constErr "raka-portofolio-backend/constants/errors"
	"raka-portofolio-backend/domains/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CertificateRepository struct {
	db *gorm.DB
}

type ICertificateRepository interface {
	FindAllCertificate(context.Context) ([]models.Certificate, error)
	FindByUUID(context.Context, string) (*models.Certificate, error)
	Create(context.Context, *models.Certificate) (*models.Certificate, error)
	Update(context.Context, string, *models.Certificate) (*models.Certificate, error)
	Delete(context.Context, string) error
}

func NewCertificateRepository(db *gorm.DB) ICertificateRepository {
	return &CertificateRepository{
		db: db,
	}
}

func (r *CertificateRepository) FindAllCertificate(ctx context.Context) (
	[]models.Certificate,
	error,
) {
	var itemCertificate []models.Certificate

	if err := r.db.
		WithContext(ctx).
		First(&itemCertificate).Error; err != nil {
		return nil, err
	}

	return itemCertificate, nil

}
func (r *CertificateRepository) FindByUUID(
	ctx context.Context,
	uuid string,
) (
	*models.Certificate,
	error,
) {
	var itemCertificate *models.Certificate

	if err := r.db.
		WithContext(ctx).
		Where("uuid =?", uuid).
		First(&itemCertificate).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commErr.WrapError(constErr.ErrCertificateNotFound)
		}
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return itemCertificate, nil
}
func (r *CertificateRepository) Create(
	ctx context.Context,
	req *models.Certificate,
) (*models.Certificate,
	error) {
	itemCertificate := models.Certificate{
		UUID:            uuid.New(),
		CertificateName: req.CertificateName,
		Publisher:       req.Publisher,
		IDCredential:    req.IDCredential,
		Description:     req.Description,
	}

	if err := r.db.
		WithContext(ctx).
		Create(&itemCertificate).Error; err != nil {
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}
	return &itemCertificate, nil
}
func (r *CertificateRepository) Update(
	ctx context.Context,
	uuid string,
	req *models.Certificate,
) (
	*models.Certificate,
	error,
) {
	itemCertificate := models.Certificate{
		CertificateName: req.CertificateName,
		Publisher:       req.Publisher,
		IDCredential:    req.IDCredential,
		Description:     req.Description,
	}

	if err := r.db.
		WithContext(ctx).
		Where("uuid =?", uuid).
		Updates(&itemCertificate).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commErr.WrapError(constErr.ErrCertificateNotFound)
		}

		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &itemCertificate, nil
}

func (r *CertificateRepository) Delete(
	ctx context.Context,
	uuid string,
) error {
	var certificate *models.Certificate
	if err := r.db.
		WithContext(ctx).
		Where("uuid =?", uuid).Delete(certificate).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return commErr.WrapError(constErr.ErrCertificateNotFound)
		}
		return err
	}

	return nil
}
