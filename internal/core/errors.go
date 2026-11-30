package core

import "errors"

var (
	ErrNotLoggedIn = errors.New("not logged in")
	ErrEmptyAPIKey = errors.New("empty API key")
	ErrInvalidAPIKey = errors.New("API key is not valid")
	ErrOutputExists = errors.New("output already exists")
	ErrUnsupportedFile = errors.New("unsupported file type")
	ErrFileTooLarge = errors.New("document is too large")
	ErrEmptyFile = errors.New("document is empty")
	ErrNoRenderer = errors.New("no renderer for output format")
)
