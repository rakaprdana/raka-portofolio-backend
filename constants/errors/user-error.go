package errors

import "errors"

var (
	ErrUserNotFound        = errors.New("User not found")
	ErrPasswordIncorrect   = errors.New("Password is incorrect")
	ErrUsernameIncorrect   = errors.New("Username is incorrect")
	ErrPaswordDoesNotMatch = errors.New("Password does not match")
)

var UserErrors = []error{
	ErrUserNotFound,
	ErrPasswordIncorrect,
	ErrUsernameIncorrect,
	ErrPaswordDoesNotMatch,
}
