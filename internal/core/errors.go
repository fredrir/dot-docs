package core

import "errors"

var (
	// ErrNotLoggedIn means no API key is available from the environment or the
	// credential store.
	ErrNotLoggedIn = errors.New("not logged in")
	// ErrEmptyAPIKey means the user submitted an empty key.
	ErrEmptyAPIKey = errors.New("empty API key")
	// ErrInvalidAPIKey means the API rejected the key.
	ErrInvalidAPIKey = errors.New("API key is not valid")
	// ErrOutputExists means an explicitly requested output path already exists.
	ErrOutputExists = errors.New("output already exists")
	// ErrUnsupportedFile means the input extension is not a supported type.
	ErrUnsupportedFile = errors.New("unsupported file type")
	// ErrFileTooLarge means the input exceeds the documented OCR size limit.
	ErrFileTooLarge = errors.New("document is too large")
	// ErrEmptyFile means the input has no content.
	ErrEmptyFile = errors.New("document is empty")
	// ErrNoRenderer means the requested output format has no renderer wired up.
	ErrNoRenderer = errors.New("no renderer for output format")
)
