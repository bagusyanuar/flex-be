package strutil_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/pkg/strutil"
)

func TestStrutil(t *testing.T) {
	assert.Equal(t, "iced-caramel-latte-1", strutil.Slugify("Iced Caramel Latte #1!"))
	assert.Equal(t, "a***n@flex-inventory.com", strutil.MaskEmail("admin@flex-inventory.com"))
	assert.Equal(t, "0812****7890", strutil.MaskPhone("081234567890"))
	assert.Equal(t, "helloWorldTest", strutil.ToCamelCase("hello_world-test"))

	otp, err := strutil.RandomNumeric(6)
	assert.NoError(t, err)
	assert.Len(t, otp, 6)

	token, err := strutil.RandomAlphanumeric(16)
	assert.NoError(t, err)
	assert.Len(t, token, 16)
}
