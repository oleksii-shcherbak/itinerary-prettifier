package main

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

var (
	testHeader = []string{"name", "iso_country", "municipality", "icao_code", "iata_code", "coordinates"}
	laxRow     = []string{"Los Angeles International Airport", "US", "Los Angeles", "KLAX", "LAX", "-118.4, 33.9"}
	egllRow    = []string{"London Heathrow Airport", "GB", "London", "EGLL", "LHR", "-0.46, 51.47"}
	lax        = airport{name: "Los Angeles International Airport", city: "Los Angeles"}
	heathrow   = airport{name: "London Heathrow Airport", city: "London"}
)

func TestParseLookup(t *testing.T) {
	tests := []struct {
		name     string
		records  [][]string
		wantErr  error
		wantIATA map[string]airport
		wantICAO map[string]airport
	}{
		{
			name:     "valid rows",
			records:  [][]string{testHeader, laxRow, egllRow},
			wantIATA: map[string]airport{"LAX": lax, "LHR": heathrow},
			wantICAO: map[string]airport{"KLAX": lax, "EGLL": heathrow},
		},
		{
			name:     "header only",
			records:  [][]string{testHeader},
			wantIATA: map[string]airport{},
			wantICAO: map[string]airport{},
		},
		{
			name: "columns in another order",
			records: [][]string{
				{"iata_code", "coordinates", "name", "icao_code", "municipality", "iso_country"},
				{"LAX", "-118.4, 33.9", "Los Angeles International Airport", "KLAX", "Los Angeles", "US"},
			},
			wantIATA: map[string]airport{"LAX": lax},
			wantICAO: map[string]airport{"KLAX": lax},
		},
		{
			name: "duplicate code keeps last row",
			records: [][]string{
				testHeader,
				{"Duplicate --Los Angeles Airport", "US", "Elsewhere", "KLAX", "LAX", "0, 0"},
				laxRow,
			},
			wantIATA: map[string]airport{"LAX": lax},
			wantICAO: map[string]airport{"KLAX": lax},
		},
		{
			name:    "no records",
			records: [][]string{},
			wantErr: errLookupMalformed,
		},
		{
			name:    "missing column",
			records: [][]string{testHeader[:5], laxRow[:5]},
			wantErr: errLookupMalformed,
		},
		{
			name:    "row with too few cells",
			records: [][]string{testHeader, laxRow[:5]},
			wantErr: errLookupMalformed,
		},
		{
			name:    "empty cell",
			records: [][]string{testHeader, {"", "US", "Los Angeles", "KLAX", "LAX", "-118.4, 33.9"}},
			wantErr: errLookupMalformed,
		},
		{
			name:    "cell with only spaces",
			records: [][]string{testHeader, {"Los Angeles International Airport", "  ", "Los Angeles", "KLAX", "LAX", "-118.4, 33.9"}},
			wantErr: errLookupMalformed,
		},
		{
			name:    "bad row after good rows",
			records: [][]string{testHeader, laxRow, egllRow, {"Unused Airport", "US", "Nowhere", "KXXX", "XXX", ""}},
			wantErr: errLookupMalformed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseLookup(tc.records)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("parseLookup(%q) error = %v, want %v", tc.records, err, tc.wantErr)
			}
			if err != nil {
				return
			}
			if !maps.Equal(got.iata, tc.wantIATA) {
				t.Errorf("parseLookup(%q) iata = %v, want %v", tc.records, got.iata, tc.wantIATA)
			}
			if !maps.Equal(got.icao, tc.wantICAO) {
				t.Errorf("parseLookup(%q) icao = %v, want %v", tc.records, got.icao, tc.wantICAO)
			}
		})
	}
}

func TestLoadLookup(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		wantErr  error
		wantIATA map[string]airport
	}{
		{
			name:     "valid file",
			content:  "name,iso_country,municipality,icao_code,iata_code,coordinates\nLos Angeles International Airport,US,Los Angeles,KLAX,LAX,\"-118.4, 33.9\"\n",
			wantIATA: map[string]airport{"LAX": lax},
		},
		{
			name:     "windows line endings",
			content:  "name,iso_country,municipality,icao_code,iata_code,coordinates\r\nLos Angeles International Airport,US,Los Angeles,KLAX,LAX,\"-118.4, 33.9\"\r\n",
			wantIATA: map[string]airport{"LAX": lax},
		},
		{
			name:     "comma inside quotes",
			content:  "name,iso_country,municipality,icao_code,iata_code,coordinates\nLydd Airport,GB,\"Lydd, Ashford\",EGMD,LYX,\"0.93, 50.95\"\n",
			wantIATA: map[string]airport{"LYX": {name: "Lydd Airport", city: "Lydd, Ashford"}},
		},
		{
			name:    "row with extra cell",
			content: "name,iso_country,municipality,icao_code,iata_code,coordinates\nLAX Airport,US,Los Angeles,KLAX,LAX,-118.4,33.9\n",
			wantErr: errLookupMalformed,
		},
		{
			name:    "unclosed quote",
			content: "name,iso_country,municipality,icao_code,iata_code,coordinates\n\"LAX Airport,US,Los Angeles,KLAX,LAX,0\n",
			wantErr: errLookupMalformed,
		},
		{
			name:    "empty file",
			content: "",
			wantErr: errLookupMalformed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "lookup.csv")
			if err := os.WriteFile(path, []byte(tc.content), 0o644); err != nil {
				t.Fatalf("write lookup: %v", err)
			}

			got, err := loadLookup(path)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("loadLookup(%q) error = %v, want %v", tc.content, err, tc.wantErr)
			}
			if err == nil && !maps.Equal(got.iata, tc.wantIATA) {
				t.Errorf("loadLookup(%q) iata = %v, want %v", tc.content, got.iata, tc.wantIATA)
			}
		})
	}
}

func TestLoadLookupMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.csv")

	_, err := loadLookup(path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("loadLookup(%q) error = %v, want %v", path, err, os.ErrNotExist)
	}
	if errors.Is(err, errLookupMalformed) {
		t.Errorf("loadLookup(%q) error = %v, want an error that is not %v", path, err, errLookupMalformed)
	}
}
