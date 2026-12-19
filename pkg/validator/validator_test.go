package validator_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/pkg/validator"
)

func TestValidator_Struct(t *testing.T) {
	type payload struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,strongpassword"`
	}

	err := validator.Struct(payload{Email: "bad", Password: "weak"})
	assert.Error(t, err)

	var fieldErrs validator.FieldErrors
	assert.True(t, errors.As(err, &fieldErrs))
	assert.Contains(t, fieldErrs, "email")
	assert.Contains(t, fieldErrs, "password")

	err = validator.Struct(payload{Email: "user@flex-inventory.com", Password: "StrongPassword1!"})
	assert.NoError(t, err)
}
