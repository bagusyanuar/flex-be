package password_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/pkg/password"
)

func TestPassword_HashAndCompare(t *testing.T) {
	hash, err := password.Hash("SecretP@ss123")
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)

	assert.NoError(t, password.Compare(hash, "SecretP@ss123"))
	assert.ErrorIs(t, password.Compare(hash, "WrongPassword"), password.ErrPasswordMismatch)

	tooLong := strings.Repeat("a", 73)
	_, err = password.Hash(tooLong)
	assert.ErrorIs(t, err, password.ErrPasswordTooLong)
}
