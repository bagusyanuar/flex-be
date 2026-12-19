package limiter_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/pkg/limiter"
)

func TestMemoryRateLimiter(t *testing.T) {
	ctx := context.Background()
	lim := limiter.NewMemoryRateLimiter()
	key := "login:127.0.0.1"

	locked, _, err := lim.CheckLockout(ctx, key)
	assert.NoError(t, err)
	assert.False(t, locked)

	attempts, remaining, until, err := lim.RecordFailedAttempt(ctx, key, 2, time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 1, attempts)
	assert.Equal(t, 1, remaining)
	assert.Nil(t, until)

	attempts, remaining, until, err = lim.RecordFailedAttempt(ctx, key, 2, time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 2, attempts)
	assert.Equal(t, 0, remaining)
	assert.NotNil(t, until)

	locked, _, err = lim.CheckLockout(ctx, key)
	assert.NoError(t, err)
	assert.True(t, locked)

	assert.NoError(t, lim.Reset(ctx, key))
	locked, _, err = lim.CheckLockout(ctx, key)
	assert.NoError(t, err)
	assert.False(t, locked)
}
