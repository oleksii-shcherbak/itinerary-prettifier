package main

import (
	"errors"
	"fmt"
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
