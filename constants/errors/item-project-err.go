package errors

import "errors"

var (
	ErrProjectNotFound = errors.New("Project not found")
)

var ProjectError = []error{
	ErrProjectNotFound,
}
