package main

import "testing"

func TestTrimVerticalSpace(t *testing.T) {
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
			name: "nothing to change",
			text: "a\nb",
			want: "a\nb",
		},
		{
			name: "vertical tab",
			text: "a\vb",
			want: "a\nb",
		},
		{
			name: "form feed",
			text: "a\fb",
			want: "a\nb",
		},
		{
			name: "carriage return",
			text: "a\rb",
			want: "a\nb",
		},
		{
			name: "windows line ending",
			text: "a\r\nb",
			want: "a\n\nb",
		},
		{
			name: "one blank line kept",
			text: "a\n\nb",
			want: "a\n\nb",
		},
		{
			name: "two blank lines",
			text: "a\n\n\nb",
			want: "a\n\nb",
		},
		{
			name: "many blank lines",
			text: "a\n\n\n\n\n\nb",
			want: "a\n\nb",
		},
		{
			name: "converted characters form blank lines", text: "a\r\v\f\nb",
			want: "a\n\nb",
		},
		{
			name: "separate runs",
			text: "a\n\n\n\nb\n\n\nc",
			want: "a\n\nb\n\nc",
		},
		{
			name: "leading blank lines",
			text: "\n\n\n\na",
			want: "\n\na",
		},
		{
			name: "line with spaces is not blank",
			text: "a\n \n\nb",
			want: "a\n \n\nb",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := trimVerticalSpace(tc.text); got != tc.want {
				t.Errorf("trimVerticalSpace(%q) = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}
