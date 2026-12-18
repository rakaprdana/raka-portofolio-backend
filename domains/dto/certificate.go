package dto

import "github.com/google/uuid"

type CertificateRequest struct {
	CertificateName string `form:"certificateName" validate:"required"`
	Publisher       string `form:"publisher" validate:"required"`
	IDCredential    string `form:"idCredential"`
	Description     string `form:"description" validate:"required"`
}

type CertificateResponse struct {
	UUID            uuid.UUID `form:"uuid"`
	CertificateName string    `form:"certificateName" validate:"required"`
	Publisher       string    `form:"publisher" validate:"required"`
	IDCredential    string    `form:"idCredential"`
	Description     string    `form:"description" validate:"required"`
}
