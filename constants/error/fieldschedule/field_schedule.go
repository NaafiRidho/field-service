package error

import "errors"

var (
	ErrFieldScheduleNotFound   = errors.New("Field Schedule Not Found")
	ErrFieldNotScheduleIsExist = errors.New("Field Schedule Already Exist")
)

var FieldScheduleError = []error{
	ErrFieldScheduleNotFound,
	ErrFieldNotScheduleIsExist,
}
