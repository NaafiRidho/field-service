package error

import (
	errField "field-service/constants/error/field"
	errorFielSchedule "field-service/constants/error/fieldschedule"
)

func ErrMapping(err error) bool {
	allErrors := append([]error{}, GeneralError...)
	allErrors = append(append(allErrors, errField.FieldErrors[:]...), errorFielSchedule.FieldScheduleError[:]...)

	for _, item := range allErrors {
		if err.Error() == item.Error() {
			return true
		}
	}
	return false
}
