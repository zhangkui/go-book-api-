package library

import "errors"

var (
	ErrNotFound        = errors.New("resource not found")
	ErrBookUnavailable = errors.New("book is unavailable")
	ErrLoanReturned    = errors.New("loan has already been returned")
)
