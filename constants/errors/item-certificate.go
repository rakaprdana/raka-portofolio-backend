package errors

import "errors"

var (
	ErrCertificateNotFound = errors.New("Certificate not found")
)

var CertificateErrors = []error{
	ErrCertificateNotFound,
}
