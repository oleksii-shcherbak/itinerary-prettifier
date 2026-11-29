package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strings"
)

var errLookupMalformed = errors.New("airport lookup malformed")

// airport holds the names that can replace an airport code.
type airport struct {
	name string
	city string
}

// airportLookup finds airports by their IATA or ICAO code.
type airportLookup struct {
	iata map[string]airport
	icao map[string]airport
}

// loadLookup reads the airport lookup CSV at path. It returns an error
// wrapping errLookupMalformed if the file is not a valid airport lookup.
func loadLookup(path string) (airportLookup, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return airportLookup{}, fmt.Errorf("read airport lookup: %w", err)
	}

	records, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		return airportLookup{}, fmt.Errorf("%w: %v", errLookupMalformed, err)
	}

	return parseLookup(records)
}

// parseLookup builds an airportLookup from CSV records whose first record is
// the header. Every row is validated. When a code appears more than once -
// its last row wins.
func parseLookup(records [][]string) (airportLookup, error) {
	if len(records) == 0 {
		return airportLookup{}, fmt.Errorf("%w: no header row", errLookupMalformed)
	}

	header := records[0]
	columns, err := columnIndexes(header)
	if err != nil {
		return airportLookup{}, err
	}

	lookup := airportLookup{
		iata: make(map[string]airport),
		icao: make(map[string]airport),
	}
	for i, row := range records[1:] {
		err := validateRow(row, len(header))
		if err != nil {
			return airportLookup{}, fmt.Errorf("row %d: %w", i+1, err)
		}

		a := airport{
			name: row[columns["name"]],
			city: row[columns["municipality"]],
		}
		lookup.iata[row[columns["iata_code"]]] = a
		lookup.icao[row[columns["icao_code"]]] = a
	}

	return lookup, nil
}

// columnIndexes maps each column name in header to its position. It returns
// an error wrapping errLookupMalformed if required column is missing.
func columnIndexes(header []string) (map[string]int, error) {
	columns := make(map[string]int)
	for i, name := range header {
		columns[name] = i
	}

	required := []string{"name", "iso_country", "municipality", "icao_code", "iata_code", "coordinates"}
	for _, name := range required {
		if _, ok := columns[name]; !ok {
			return nil, fmt.Errorf("%w: missing column %q", errLookupMalformed, name)
		}
	}

	return columns, nil
}

// validateRow checks that row has width cells and that none of them is empty.
func validateRow(row []string, width int) error {
	if len(row) != width {
		return fmt.Errorf("%w: %d cells, want %d", errLookupMalformed, len(row), width)
	}
	for _, cell := range row {
		if strings.TrimSpace(cell) == "" {
			return fmt.Errorf("%w: empty cell", errLookupMalformed)
		}
	}

	return nil
}
