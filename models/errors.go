package models

import "errors"

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("record not found")

// ErrConflict is returned when a record violates a unique constraint.
var ErrConflict = errors.New("record already exists")
