package error

import "errors"

var (
	ErrFieldNotFound = errors.New("Field Not Found")
)

var FieldErrors = []error{
	ErrFieldNotFound,
}