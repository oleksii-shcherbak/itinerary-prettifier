package main

import "testing"

func TestFormatDates(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{
			name: "empty text",
			text: "",
			want: "",
		},
		{
			name: "no timestamps",
			text: "Flight BA249",
			want: "Flight BA249",
		},
		{
			name: "date",
			text: "D(2007-04-05T12:30-02:00)",
			want: "05 Apr 2007",
		},
		{
			name: "12 hour time",
			text: "T12(2007-04-05T12:30-02:00)",
			want: "12:30PM (-02:00)",
		},
		{
			name: "12 hour morning time",
			text: "T12(2007-04-06T06:15Z)",
			want: "06:15AM (+00:00)",
		},
		{
			name: "24 hour time",
			text: "T24(2007-04-05T12:30-02:00)",
			want: "12:30 (-02:00)",
		},
		{
			name: "zulu time",
			text: "T24(2007-04-06T06:15Z)",
			want: "06:15 (+00:00)",
		},
		{
			name: "inside a sentence",
			text: "Date: D(2007-04-05T12:30-02:00).",
			want: "Date: 05 Apr 2007.",
		},
		{
			name: "several timestamps",
			text: "D(2007-04-05T12:30-02:00) at T24(2007-04-05T12:30-02:00)",
			want: "05 Apr 2007 at 12:30 (-02:00)",
		},
		{
			name: "leap day",
			text: "D(2024-02-29T10:00Z)",
			want: "29 Feb 2024",
		},
		{
			name: "unknown clock T13",
			text: "T13(2007-04-05T12:30-02:00)",
			want: "T13(2007-04-05T12:30-02:00)",
		},
		{
			name: "malformed offset",
			text: "T12(2007-04-05T12:30-2:00)",
			want: "T12(2007-04-05T12:30-2:00)",
		},
		{
			name: "invalid calendar date",
			text: "D(2007-02-30T12:30-02:00)",
			want: "D(2007-02-30T12:30-02:00)",
		},
		{
			name: "missing offset",
			text: "D(2007-04-05T12:30)",
			want: "D(2007-04-05T12:30)",
		},
		{
			name: "missing closing bracket",
			text: "D(2007-04-05T12:30-02:00",
			want: "D(2007-04-05T12:30-02:00",
		},
		{
			name: "invalid then valid",
			text: "D(2007-02-30T12:30-02:00) D(2007-04-05T12:30-02:00)",
			want: "D(2007-02-30T12:30-02:00) 05 Apr 2007",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatDates(tc.text); got != tc.want {
				t.Errorf("formatDates(%q) = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}
