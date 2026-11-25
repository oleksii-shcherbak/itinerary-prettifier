package main

import "strings"

// trimVerticalSpace converts vertical tabs, form feeds and carriage returns
// in text to newlines, then reduces every run of blank lines to a single one.
func trimVerticalSpace(text string) string {
	verticalSpace := strings.NewReplacer("\v", "\n", "\f", "\n", "\r", "\n")
	text = verticalSpace.Replace(text)

	for strings.Contains(text, "\n\n\n") {
		text = strings.ReplaceAll(text, "\n\n\n", "\n\n")
	}

	return text
}
