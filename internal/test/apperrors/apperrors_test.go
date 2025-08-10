package apperrors_test

import (
	"errors"
	"testing"
	"tiny_url/internal/apperrors"
)

func TestErrInvalidURL(t *testing.T) {
	err := apperrors.ErrInvalidURL

	if err == nil {
		t.Error("ErrInvalidURL should not be nil")
	}

	expected := "invalid URL"
	if err.Error() != expected {
		t.Errorf("ErrInvalidURL.Error() = %v, want %v", err.Error(), expected)
	}
}

func TestErrDomainNotAllowed(t *testing.T) {
	err := apperrors.ErrDomainNotAllowed

	if err == nil {
		t.Error("ErrDomainNotAllowed should not be nil")
	}

	expected := "domain not allowed"
	if err.Error() != expected {
		t.Errorf("ErrDomainNotAllowed.Error() = %v, want %v", err.Error(), expected)
	}
}

func TestErrURLNotFound(t *testing.T) {
	err := apperrors.ErrURLNotFound

	if err == nil {
		t.Error("ErrURLNotFound should not be nil")
	}

	expected := "URL not found"
	if err.Error() != expected {
		t.Errorf("ErrURLNotFound.Error() = %v, want %v", err.Error(), expected)
	}
}

func TestErrorsAreDistinct(t *testing.T) {
	if apperrors.ErrInvalidURL == apperrors.ErrDomainNotAllowed {
		t.Error("ErrInvalidURL and ErrDomainNotAllowed should be different errors")
	}

	if apperrors.ErrInvalidURL == apperrors.ErrURLNotFound {
		t.Error("ErrInvalidURL and ErrURLNotFound should be different errors")
	}

	if apperrors.ErrDomainNotAllowed == apperrors.ErrURLNotFound {
		t.Error("ErrDomainNotAllowed and ErrURLNotFound should be different errors")
	}
}

func TestErrorsIsCompatibility(t *testing.T) {
	if !errors.Is(apperrors.ErrInvalidURL, apperrors.ErrInvalidURL) {
		t.Error("errors.Is should work with ErrInvalidURL")
	}

	if !errors.Is(apperrors.ErrDomainNotAllowed, apperrors.ErrDomainNotAllowed) {
		t.Error("errors.Is should work with ErrDomainNotAllowed")
	}

	if !errors.Is(apperrors.ErrURLNotFound, apperrors.ErrURLNotFound) {
		t.Error("errors.Is should work with ErrURLNotFound")
	}

	if errors.Is(apperrors.ErrInvalidURL, apperrors.ErrURLNotFound) {
		t.Error("errors.Is should return false for different errors")
	}
}
