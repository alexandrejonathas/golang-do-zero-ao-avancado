package errs_test

import (
	"testing"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/stretchr/testify/assert"
)

func TestValidateStruct(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		message string
	}{
		{"valid", struct {
			Name string `validate:"required"`
		}{"campaign"}, ""},
		{"required", struct {
			Name string `validate:"required"`
		}{}, "name is required"},
		{"min", struct {
			Name string `validate:"min=3"`
		}{"ab"}, "name is required with min 3"},
		{"max", struct {
			Name string `validate:"max=3"`
		}{"abcd"}, "name is required with max 3"},
		{"email", struct {
			Email string `validate:"email"`
		}{"invalid"}, "email is invalid"},
		{"other validation", struct {
			Number int `validate:"gt=0"`
		}{0}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := errs.ValidateStruct(tc.input)
			if tc.message == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.message)
			}
		})
	}
}
