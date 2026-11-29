// This tool converts dates, times, and airport codes in a flight itinerary from a concise format into an easily human-readable one.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// run executes the program with args and returns its exit code.
// Requested usage goes to stdout; every error goes to stderr.
func run(args []string, stdout, stderr io.Writer) int {
	inputPath, outputPath, lookupPath, err := parseArgs(args)
	if errors.Is(err, errHelp) {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, usage)
		return 1
	}

	input, err := os.ReadFile(inputPath)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stderr, "Input not found.")
		return 1
	}
	if err != nil {
		fmt.Fprintf(stderr, "read input: %v\n", err)
		return 1
	}

	lookup, err := loadLookup(lookupPath)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stderr, "Airport lookup not found.")
		return 1
	}
	if errors.Is(err, errLookupMalformed) {
		fmt.Fprintln(stderr, "Airport lookup malformed.")
		return 1
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	output := prettify(string(input), lookup)

	err = os.WriteFile(outputPath, []byte(output), 0o644)
	if err != nil {
		fmt.Fprintf(stderr, "write output: %v\n", err)
		return 1
	}

	return 0
}

// prettify turns a concise itinerary into a human-readable one. Vertical
// whitespace is trimmed -> then dates and times are formatted -> then airport
// codes are replaced last so that no other rule runs over inserted names.
func prettify(text string, lookup airportLookup) string {
	text = trimVerticalSpace(text)
	text = formatDates(text)
	text = replaceAirportCodes(text, lookup)
	return text
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
