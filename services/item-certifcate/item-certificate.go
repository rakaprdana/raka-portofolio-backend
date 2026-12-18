package services

import (
	"context"
	commErr "raka-portofolio-backend/common/errors"
	constErr "raka-portofolio-backend/constants/errors"
	"raka-portofolio-backend/domains/dto"
	"raka-portofolio-backend/domains/models"
	"raka-portofolio-backend/repositories"
)

type CertificateService struct {
	repositories repositories.IRepositoryRegistry
}

type ICertificateService interface {
	GetAllCertificate(context.Context) ([]dto.CertificateResponse, error)
	GetByUUID(context.Context, string) (*dto.CertificateResponse, error)
	Create(context.Context, *dto.CertificateRequest) (*dto.CertificateResponse, error)
	Update(context.Context, string, *dto.CertificateRequest) (*dto.CertificateResponse, error)
	Delete(context.Context, string) error
}

func NewCertificateService(repositories repositories.IRepositoryRegistry) ICertificateService {
	return &CertificateService{
		repositories: repositories,
	}
}

func (s *CertificateService) GetAllCertificate(ctx context.Context) (
	[]dto.CertificateResponse,
	error,
) {
	certificates, err := s.repositories.GetCertificate().FindAllCertificate(ctx)
	if err != nil {
		return nil, err
	}

	certiResult := make([]dto.CertificateResponse, 0, len(certificates))
	for _, certificate := range certificates {
		certiResult = append(certiResult, dto.CertificateResponse{
			UUID:            certificate.UUID,
			CertificateName: certificate.CertificateName,
			Publisher:       certificate.Publisher,
			IDCredential:    *certificate.IDCredential,
			Description:     certificate.Description,
		})
	}

	return certiResult, nil

}
func (s *CertificateService) GetByUUID(ctx context.Context, uuid string) (
	*dto.CertificateResponse,
	error,
) {
	certificate, err := s.repositories.GetCertificate().FindByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}

	certiResult := &dto.CertificateResponse{
		UUID:            certificate.UUID,
		CertificateName: certificate.CertificateName,
		Publisher:       certificate.Publisher,
		IDCredential:    *certificate.IDCredential,
		Description:     certificate.Description,
	}

	return certiResult, nil
}
func (s *CertificateService) Create(
	ctx context.Context,
	req *dto.CertificateRequest,
) (
	*dto.CertificateResponse,
	error,
) {
	var certificate *models.Certificate

	err := s.repositories.Transaction(ctx, func(txRepo repositories.IRepositoryRegistry) error {
		var err error
		certificate, err = txRepo.GetCertificate().Create(ctx, &models.Certificate{
			CertificateName: certificate.CertificateName,
			Publisher:       certificate.Publisher,
			IDCredential:    certificate.IDCredential,
			Description:     certificate.Description,
		})

		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	certiResult := &dto.CertificateResponse{
		UUID:            certificate.UUID,
		CertificateName: certificate.CertificateName,
		Publisher:       certificate.Publisher,
		IDCredential:    *certificate.IDCredential,
		Description:     certificate.Description,
	}

	return certiResult, nil
}
func (s *CertificateService) Update(
	ctx context.Context,
	uuid string,
	req *dto.CertificateRequest,
) (
	*dto.CertificateResponse,
	error,
) {
	var certificate *models.Certificate

	err := s.repositories.Transaction(ctx, func(txRepo repositories.IRepositoryRegistry) error {
		var err error

		certificate, err = txRepo.GetCertificate().FindByUUID(ctx, uuid)
		if err != nil {
			return err
		}

		_, err = txRepo.GetCertificate().Update(ctx, uuid, &models.Certificate{
			CertificateName: certificate.CertificateName,
			Publisher:       certificate.Publisher,
			IDCredential:    certificate.IDCredential,
			Description:     certificate.Description,
		})

		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	certiResult := &dto.CertificateResponse{
		UUID:            certificate.UUID,
		CertificateName: certificate.CertificateName,
		Publisher:       certificate.Publisher,
		IDCredential:    *certificate.IDCredential,
		Description:     certificate.Description,
	}
	return certiResult, nil
}

func (s *CertificateService) Delete(
	ctx context.Context,
	uuid string,
) error {
	err := s.repositories.Transaction(ctx, func(txRepo repositories.IRepositoryRegistry) error {
		var err error
		_, err = txRepo.GetCertificate().FindByUUID(ctx, uuid)
		if err != nil {
			return commErr.WrapError(constErr.ErrCertificateNotFound)
		}
		if err = txRepo.GetCertificate().Delete(ctx, uuid); err != nil {
			return commErr.WrapError(constErr.ErrSQLError)
		}

		return nil
	})

	if err != nil {
		return err
	}

	return nil
}
