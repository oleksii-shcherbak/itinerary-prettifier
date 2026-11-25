// This tool converts dates, times, and airport codes in a flight itinerary from a concise format into an easily human-readable one.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const usage = "itinerary usage:\ngo run . ./input.txt ./output.txt ./airport-lookup.csv"

var (
	errHelp     = errors.New("help requested")
	errArgCount = errors.New("wrong number of arguments")
)

// parseArgs returns the input, output and airport lookup paths from args.
// It returns errHelp when args is a single "-h" flag, and an error wrapping
// errArgCount when args does not hold exactly three paths.
func parseArgs(args []string) (string, string, string, error) {
	if len(args) == 1 && args[0] == "-h" {
		return "", "", "", errHelp
	}
	if len(args) != 3 {
		return "", "", "", fmt.Errorf("%w: got %d, want 3", errArgCount, len(args))
	}

	return args[0], args[1], args[2], nil
}

// run executes the program with args and returns its exit code.
// Requested usage goes to stdout; every error goes to stderr.
func run(args []string, stdout, stderr io.Writer) int {
	// Lookup path is ignored until lookup loading is added.
	inputPath, outputPath, _, err := parseArgs(args)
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

	err = os.WriteFile(outputPath, input, 0o644)
	if err != nil {
		fmt.Fprintf(stderr, "write output: %v\n", err)
		return 1
	}

	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
