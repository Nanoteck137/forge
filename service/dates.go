package service

import (
	"fmt"
	"strings"
	"time"
)

func normalizeDueDate(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}

	if _, err := time.Parse("2006-01-02", value); err == nil {
		return value + "T00:00:00Z", nil
	}

	if _, err := time.Parse(time.RFC3339, value); err == nil {
		return value, nil
	}

	return "", fmt.Errorf("due date must be YYYY-MM-DD or RFC3339")
}
