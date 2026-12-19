package ptr_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/pkg/ptr"
)

func TestPtrHelpers(t *testing.T) {
	p := ptr.Ptr("hello")
	assert.NotNil(t, p)
	assert.Equal(t, "hello", *p)

	var nilStr *string
	assert.Equal(t, "default", ptr.ValOrDefault(nilStr, "default"))
	assert.Equal(t, "hello", ptr.ValOrDefault(p, "default"))
	assert.Equal(t, "", ptr.Val(nilStr))
	assert.Equal(t, "hello", ptr.Val(p))

	var nilSlice []string
	nonNil := ptr.EmptySlice(nilSlice)
	assert.NotNil(t, nonNil)
	assert.Empty(t, nonNil)

	ensured := ptr.EnsureNonNilSlice(nilSlice)
	assert.NotNil(t, ensured)

	assert.True(t, ptr.Equal(nilStr, nilStr))
	assert.False(t, ptr.Equal(nilStr, p))
	assert.True(t, ptr.Equal(p, ptr.Ptr("hello")))
	assert.False(t, ptr.Equal(p, ptr.Ptr("world")))
}
