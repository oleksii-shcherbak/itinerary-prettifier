package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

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
	lookupPath := writeFile(t, dir, "lookup.csv", testLookupCSV)
	args := []string{filepath.Join(dir, "missing.txt"), outputPath, lookupPath}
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

func TestRunLookupErrors(t *testing.T) {
	tests := []struct {
		name       string
		lookup     string
		wantStderr string
	}{
		{
			name:       "lookup does not exist",
			wantStderr: "Airport lookup not found.\n",
		},
		{
			name:       "lookup has an empty cell",
			lookup:     "name,iso_country,municipality,icao_code,iata_code,coordinates\nX Airport,US,X,KXXX,XXX,\n",
			wantStderr: "Airport lookup malformed.\n",
		},
		{
			name:       "lookup is missing a column",
			lookup:     "name,iso_country,municipality,icao_code,iata_code\nX Airport,US,X,KXXX,XXX\n",
			wantStderr: "Airport lookup malformed.\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			inputPath := writeFile(t, dir, "input.txt", "#LAX\n")
			outputPath := writeFile(t, dir, "output.txt", "old output")
			lookupPath := filepath.Join(dir, "lookup.csv")
			if tc.lookup != "" {
				lookupPath = writeFile(t, dir, "lookup.csv", tc.lookup)
			}
			args := []string{inputPath, outputPath, lookupPath}
			var stdout, stderr bytes.Buffer

			code := run(args, &stdout, &stderr)
			if code != 1 {
				t.Errorf("run(%q) = %d, want 1", args, code)
			}
			if got := stderr.String(); got != tc.wantStderr {
				t.Errorf("run(%q) stderr = %q, want %q", args, got, tc.wantStderr)
			}
			got, err := os.ReadFile(outputPath)
			if err != nil {
				t.Fatalf("read output: %v", err)
			}
			if string(got) != "old output" {
				t.Errorf("run(%q) overwrote output with %q, want it unchanged", args, got)
			}
		})
	}
}

func TestRunWritesOutput(t *testing.T) {
	dir := t.TempDir()
	inputPath := writeFile(t, dir, "input.txt", specInput)
	lookupPath := writeFile(t, dir, "lookup.csv", testLookupCSV)
	outputPath := filepath.Join(dir, "output.txt")
	args := []string{inputPath, outputPath, lookupPath}
	var stdout, stderr bytes.Buffer

	code := run(args, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run(%q) = %d, want 0 (stderr: %q)", args, code, stderr.String())
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("run(%q) printed stdout %q and stderr %q, want nothing", args, stdout.String(), stderr.String())
	}

	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if string(got) != specOutput {
		t.Errorf("run(%q) wrote %q, want %q", args, got, specOutput)
	}
}

const testLookupCSV = "name,iso_country,municipality,icao_code,iata_code,coordinates\n" +
	"Los Angeles International Airport,US,Los Angeles,KLAX,LAX,\"-118.4, 33.9\"\n" +
	"London Heathrow Airport,GB,London,EGLL,LHR,\"-0.46, 51.47\"\n"

// writeFile creates a file called name with content inside dir and returns its path.
func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}

	return path
}

const (
	specInput = "Passenger: Jane Doe\n" +
		"Flight: BA249\n" +
		"\n" +
		"Departure: #LAX\n" +
		"Departure date: D(2007-04-05T12:30-02:00)\n" +
		"Departure time: T12(2007-04-05T12:30-02:00)\n" +
		"\n" +
		"\n" +
		"\n" +
		"Arrival: ##EGLL\n" +
		"Arrival date: D(2007-04-06T06:15Z)\n" +
		"Arrival time: T24(2007-04-06T06:15Z)\n" +
		"\n" +
		"Thank you for booking with us.\n"

	specOutput = "Passenger: Jane Doe\n" +
		"Flight: BA249\n" +
		"\n" +
		"Departure: Los Angeles International Airport\n" +
		"Departure date: 05 Apr 2007\n" +
		"Departure time: 12:30PM (-02:00)\n" +
		"\n" +
		"Arrival: London Heathrow Airport\n" +
		"Arrival date: 06 Apr 2007\n" +
		"Arrival time: 06:15 (+00:00)\n" +
		"\n" +
		"Thank you for booking with us.\n"
)

func TestPrettify(t *testing.T) {
	lookup := airportLookup{
		iata: map[string]airport{"LAX": lax},
		icao: map[string]airport{"EGLL": heathrow},
	}

	tests := []struct {
		name string
		text string
		want string
	}{
		{
			name: "example from the spec",
			text: specInput,
			want: specOutput,
		},
		{
			name: "city name",
			text: "Fly to *##EGLL\r\n",
			want: "Fly to London\n\n",
		},
		{
			name: "unknown code and invalid date",
			text: "#XYZ on D(2007-02-30T12:30Z)",
			want: "#XYZ on D(2007-02-30T12:30Z)",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := prettify(tc.text, lookup); got != tc.want {
				t.Errorf("prettify(%q) = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}
