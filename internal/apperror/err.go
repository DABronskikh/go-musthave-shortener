package apperror

import "errors"

var (
	ErrBadRequest       = errors.New("bad request")
	ErrShortURLNotFound = errors.New("short URL not found")
	ErrInvalidUrlFormat = errors.New("invalid url format")
)
