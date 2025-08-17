package validator

import (
	"regexp"

	"github.com/go-playground/validator"
)

var V *validator.Validate

func InitValidator() {
	V = validator.New()

	V.RegisterValidation("phone", phoneValidation)
	V.RegisterValidation("pan", panValidation)
}

func panValidation(f validator.FieldLevel) bool {
	re := regexp.MustCompile(`^[A-Z]{5}[0-9]{4}[A-Z]{1}$`)
	return re.MatchString(f.Field().String())
}

func phoneValidation(f validator.FieldLevel) bool {
	re := regexp.MustCompile(`^[6-9][0-9]{9}$`)
	return re.MatchString(f.Field().String())
}

func ValidateStruct(s interface{}) error {
	return V.Struct(s)
}
