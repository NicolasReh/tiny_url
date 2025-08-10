package apperrors

import "errors"

var (
	ErrInvalidURL       = errors.New("invalid URL")
	ErrDomainNotAllowed = errors.New("domain not allowed")

	ErrURLNotFound = errors.New("URL not found")
)

