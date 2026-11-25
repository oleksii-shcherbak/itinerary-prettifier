package main

import (
	"strings"
	"time"
)

const isoLayout = "2006-01-02T15:04Z07:00"

// formatDates replaces every D(...), T12(...) and T24(...) in text with a
// readable date or time. Values that are malformed or invalid are left unchanged.
func formatDates(text string) string {
	text = replaceTimestamps(text, "D(", "02 Jan 2006")
	text = replaceTimestamps(text, "T12(", "03:04PM (-07:00)")
	text = replaceTimestamps(text, "T24(", "15:04 (-07:00)")
	return text
}

// replaceTimestamps replaces every marker(...) in text with its value
// formatted by layout. Values that cannot be parsed are left unchanged.
func replaceTimestamps(text, marker, layout string) string {
	var result strings.Builder

	for {
		start := strings.Index(text, marker)
		if start == -1 {
			break
		}
		end := strings.Index(text[start:], ")")
		if end == -1 {
			break
		}
		end += start

		result.WriteString(text[:start])
		value := text[start+len(marker) : end]

		t, err := time.Parse(isoLayout, value)
		if err != nil {
			result.WriteString(text[start : end+1])
		} else {
			result.WriteString(t.Format(layout))
		}

		text = text[end+1:]
	}

	result.WriteString(text)
	return result.String()
}
