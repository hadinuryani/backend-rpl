package utils

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// TrimStrings applies strings.TrimSpace to each provided non-nil string pointer.
func TrimStrings(fields ...*string) {
	for _, f := range fields {
		if f != nil {
			*f = strings.TrimSpace(*f)
		}
	}
}

// ParseStrictTimeHHMM validates an exact 24-hour "HH:MM" time string.
func ParseStrictTimeHHMM(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	parts := strings.Split(trimmed, ":")
	if len(parts) != 2 || len(parts[0]) == 0 || len(parts[1]) != 2 {
		return "", false
	}
	hour, errH := strconv.Atoi(parts[0])
	minute, errM := strconv.Atoi(parts[1])
	if errH != nil || errM != nil || hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return "", false
	}
	return fmt.Sprintf("%02d:%02d", hour, minute), true
}

// ParseDateOnly parses a strict YYYY-MM-DD date string.
func ParseDateOnly(raw string) (time.Time, error) {
	return time.Parse("2006-01-02", strings.TrimSpace(raw))
}
