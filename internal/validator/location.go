package validator

import "fmt"

type ValidationError struct {
	Field   string
	Message string
}

func (v ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", v.Field, v.Message)
}

func ValidateLatitude(lat float64) error {
	if lat < -90 || lat > 90 {
		return ValidationError{
			Field:   "latitude",
			Message: "deve estar entre -90 e 90",
		}
	}
	return nil
}

func ValidateLongitude(lng float64) error {
	if lng < -180 || lng > 180 {
		return ValidationError{
			Field:   "longitude",
			Message: "deve estar entre -180 e 180",
		}
	}
	return nil
}

func ValidateLocationName(name string) error {
	if name == "" {
		return ValidationError{
			Field:   "name",
			Message: "é obrigatório",
		}
	}
	if len(name) > 255 {
		return ValidationError{
			Field:   "name",
			Message: "não pode ter mais de 255 caracteres",
		}
	}
	return nil
}

func ValidateCategoryName(name string) error {
	if name == "" {
		return ValidationError{
			Field:   "name",
			Message: "é obrigatório",
		}
	}
	if len(name) > 100 {
		return ValidationError{
			Field:   "name",
			Message: "não pode ter mais de 100 caracteres",
		}
	}
	return nil
}
