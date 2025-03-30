package utils

import (
	"fmt"
	"time"
)

// parseTime attempts to parse a time string using multiple formats
func ParseTime(timeStr string) (time.Time, error) {
	// Try different time formats
	formats := []string{
		time.RFC3339,                          // Format like: 2025-03-30T16:50:12Z
		"2006-01-02T15:04:05.999999999-07:00", // Format with nanoseconds and timezone
		"2006-01-02 15:04:05",                 // SQLite default format
		"2006-01-02",                          // Just date
	}

	var t time.Time
	var err error

	for _, format := range formats {
		t, err = time.Parse(format, timeStr)
		if err == nil {
			return t, nil
		}
	}

	// If all formats fail, return the last error
	return time.Time{}, fmt.Errorf("could not parse time with any known format: %v", err)
}
