package domain

import "strings"

// Status represents the operational state of a material catalog record.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// IsValid checks whether the status is a supported enum value.
func (s Status) IsValid() bool {
	return s == StatusActive || s == StatusInactive
}

// NormalizeCode trims whitespace and uppercases a catalog code/SKU.
func NormalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func trimOptional(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
