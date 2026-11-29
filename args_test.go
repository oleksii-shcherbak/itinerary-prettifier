package main

import (
	"errors"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantInput  string
		wantOutput string
		wantLookup string
		wantErr    error
	}{
		{
			name:    "no arguments",
			args:    []string{},
			wantErr: errArgCount,
		},
		{
			name:    "help flag",
			args:    []string{"-h"},
			wantErr: errHelp,
		},
		{
			name:    "too few arguments",
			args:    []string{"a", "b"},
			wantErr: errArgCount,
		},
		{
			name:       "three paths",
			args:       []string{"a", "b", "c"},
			wantInput:  "a",
			wantOutput: "b",
			wantLookup: "c",
		},
		{
			name:    "too many arguments",
			args:    []string{"a", "b", "c", "d"},
			wantErr: errArgCount,
		},
		{
			name:       "help flag among three arguments",
			args:       []string{"-h", "b", "c"},
			wantInput:  "-h",
			wantOutput: "b",
			wantLookup: "c",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input, output, lookup, err := parseArgs(tc.args)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("parseArgs(%q) error = %v, want %v", tc.args, err, tc.wantErr)
			}
			if input != tc.wantInput || output != tc.wantOutput || lookup != tc.wantLookup {
				t.Errorf("parseArgs(%q) = %q, %q, %q, want %q, %q, %q",
					tc.args, input, output, lookup, tc.wantInput, tc.wantOutput, tc.wantLookup)
			}
		})
	}
}
