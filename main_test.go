package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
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

func TestRunUsage(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			name:       "help flag",
			args:       []string{"-h"},
			wantCode:   0,
			wantStdout: usage + "\n",
		},
		{
			name:       "no arguments",
			args:       []string{},
			wantCode:   1,
			wantStderr: usage + "\n",
		},
		{
			name:       "too many arguments",
			args:       []string{"a", "b", "c", "d"},
			wantCode:   1,
			wantStderr: usage + "\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, &stdout, &stderr)
			if code != tc.wantCode {
				t.Errorf("run(%q) = %d, want %d", tc.args, code, tc.wantCode)
			}
			if got := stdout.String(); got != tc.wantStdout {
				t.Errorf("run(%q) stdout = %q, want %q", tc.args, got, tc.wantStdout)
			}
			if got := stderr.String(); got != tc.wantStderr {
				t.Errorf("run(%q) stderr = %q, want %q", tc.args, got, tc.wantStderr)
			}
		})
	}
}

func TestRunMissingInput(t *testing.T) {
	dir := t.TempDir()
	outputPath := filepath.Join(dir, "output.txt")
	args := []string{filepath.Join(dir, "missing.txt"), outputPath, filepath.Join(dir, "lookup.csv")}
	var stdout, stderr bytes.Buffer

	code := run(args, &stdout, &stderr)
	if code != 1 {
		t.Errorf("run(%q) = %d, want 1", args, code)
	}
	if got, want := stderr.String(), "Input not found.\n"; got != want {
		t.Errorf("run(%q) stderr = %q, want %q", args, got, want)
	}
	if _, err := os.Stat(outputPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("run(%q) created %s, want no output file", args, outputPath)
	}
}

func TestRunWritesOutput(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.txt")
	outputPath := filepath.Join(dir, "output.txt")
	want := "Passenger: Jane Doe\n"

	if err := os.WriteFile(inputPath, []byte(want), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	args := []string{inputPath, outputPath, filepath.Join(dir, "lookup.csv")}
	var stdout, stderr bytes.Buffer

	code := run(args, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run(%q) = %d, want 0 (stderr: %q)", args, code, stderr.String())
	}

	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if string(got) != want {
		t.Errorf("run(%q) wrote %q, want %q", args, got, want)
	}
}
