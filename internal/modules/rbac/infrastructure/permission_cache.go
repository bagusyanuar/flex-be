package infrastructure

import (
	"sync"

	"github.com/bagusyanuar/flex-be/internal/modules/rbac/domain"
)

// CachedAuthEntry holds cached roles and permission set for a user.
type CachedAuthEntry struct {
	IsAdministrator bool
	Roles           []domain.RoleSummary
	Permissions     []string
	PermissionSet   map[string]struct{}
}

// PermissionCache provides thread-safe in-memory caching for user permissions.
type PermissionCache struct {
	mu      sync.RWMutex
	entries map[string]CachedAuthEntry
}

// NewPermissionCache creates a new PermissionCache.
func NewPermissionCache() *PermissionCache {
	return &PermissionCache{
		entries: make(map[string]CachedAuthEntry),
	}
}

// Get returns a cached authorization entry if present.
func (c *PermissionCache) Get(userID string) (CachedAuthEntry, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.entries[userID]
	return entry, ok
}

// Set stores a user's authorization entry in the cache.
func (c *PermissionCache) Set(userID string, info domain.UserAuthInfo) CachedAuthEntry {
	permSet := make(map[string]struct{}, len(info.Permissions))
	for _, p := range info.Permissions {
		permSet[p] = struct{}{}
	}
	entry := CachedAuthEntry{
		IsAdministrator: info.IsAdministrator,
		Roles:           info.Roles,
		Permissions:     info.Permissions,
		PermissionSet:   permSet,
	}

	c.mu.Lock()
	c.entries[userID] = entry
	c.mu.Unlock()
	return entry
}

// InvalidateUser removes a single user's cached permissions (e.g. on role reassignment).
func (c *PermissionCache) InvalidateUser(userID string) {
	c.mu.Lock()
	delete(c.entries, userID)
	c.mu.Unlock()
}

// InvalidateAll clears the entire cache (e.g. when a role's permissions or status change).
func (c *PermissionCache) InvalidateAll() {
	c.mu.Lock()
	c.entries = make(map[string]CachedAuthEntry)
	c.mu.Unlock()
}
