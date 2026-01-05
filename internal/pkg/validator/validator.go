package validator

import (
	"reflect"
	"regexp"
	"strings"
	"sync"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"winner-spider/internal/pkg/errors"
)

var (
	validate *validator.Validate
	once     sync.Once
)

// Init initializes the custom validator with gin
func Init() {
	once.Do(func() {
		if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
			validate = v

			// Use JSON tag name for field names in error messages
			v.RegisterTagNameFunc(func(fld reflect.StructField) string {
				name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
				if name == "-" {
					return fld.Name
				}
				return name
			})

			// Register custom validators
			registerCustomValidators(v)
		}
	})
}

// registerCustomValidators registers all custom validation rules
func registerCustomValidators(v *validator.Validate) {
	// Username validation: alphanumeric and underscore, 3-50 chars
	v.RegisterValidation("username", validateUsername)

	// Password strength: at least one uppercase, lowercase, number
	v.RegisterValidation("password_strength", validatePasswordStrength)

	// Phone number validation
	v.RegisterValidation("phone", validatePhone)

	// Chinese ID card validation
	v.RegisterValidation("idcard", validateIDCard)
}

// validateUsername validates username format
func validateUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()
	if len(username) < 3 || len(username) > 50 {
		return false
	}
	matched, _ := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9_]*$`, username)
	return matched
}

// validatePasswordStrength validates password complexity
func validatePasswordStrength(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	if len(password) < 8 {
		return false
	}

	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)

	return hasUpper && hasLower && hasNumber
}

// validatePhone validates phone number format
func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	// Support various phone formats
	matched, _ := regexp.MatchString(`^1[3-9]\d{9}$`, phone)
	return matched
}

// validateIDCard validates Chinese ID card number
func validateIDCard(fl validator.FieldLevel) bool {
	idcard := fl.Field().String()
	// 18-digit ID card
	matched, _ := regexp.MatchString(`^\d{17}[\dXx]$`, idcard)
	return matched
}

// ValidationError represents a single validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ParseValidationErrors converts validator errors to a structured format
func ParseValidationErrors(err error) []ValidationError {
	var validationErrors []ValidationError

	if errs, ok := err.(validator.ValidationErrors); ok {
		for _, e := range errs {
			validationErrors = append(validationErrors, ValidationError{
				Field:   e.Field(),
				Message: getErrorMessage(e),
			})
		}
	}

	return validationErrors
}

// getErrorMessage returns a human-readable error message for validation errors
func getErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return "Value is too short (minimum: " + e.Param() + ")"
	case "max":
		return "Value is too long (maximum: " + e.Param() + ")"
	case "len":
		return "Value must be exactly " + e.Param() + " characters"
	case "username":
		return "Username must start with a letter and contain only letters, numbers, and underscores (3-50 characters)"
	case "password_strength":
		return "Password must be at least 8 characters with uppercase, lowercase, and number"
	case "phone":
		return "Invalid phone number format"
	case "idcard":
		return "Invalid ID card number format"
	case "oneof":
		return "Value must be one of: " + e.Param()
	case "url":
		return "Invalid URL format"
	case "uuid":
		return "Invalid UUID format"
	case "numeric":
		return "Value must be numeric"
	case "alphanum":
		return "Value must be alphanumeric"
	case "gte":
		return "Value must be greater than or equal to " + e.Param()
	case "lte":
		return "Value must be less than or equal to " + e.Param()
	case "gt":
		return "Value must be greater than " + e.Param()
	case "lt":
		return "Value must be less than " + e.Param()
	case "eqfield":
		return "Value must match " + e.Param()
	default:
		return "Invalid value for " + e.Field()
	}
}

// ToAppError converts validation errors to AppError
func ToAppError(err error) *errors.AppError {
	validationErrors := ParseValidationErrors(err)
	if len(validationErrors) > 0 {
		// Return the first error message
		return errors.ErrValidation.WithMessage(validationErrors[0].Message)
	}
	return errors.ErrValidation.WithError(err)
}

// Get returns the validator instance
func Get() *validator.Validate {
	return validate
}
