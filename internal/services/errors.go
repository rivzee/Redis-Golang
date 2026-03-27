package services

import "errors"

// ErrNotFound signals that the requested resource does not exist.
var ErrNotFound = errors.New("not found")

// ErrValidation signals that the client supplied invalid input.
var ErrValidation = errors.New("validation error")
