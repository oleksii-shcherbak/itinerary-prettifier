package main

import "testing"

func TestReplaceAirportCodes(t *testing.T) {
	lookup := airportLookup{
		iata: map[string]airport{"LAX": lax, "LHR": heathrow},
		icao: map[string]airport{"KLAX": lax, "EGLL": heathrow},
	}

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
			name: "no codes",
			text: "Flight BA249",
			want: "Flight BA249",
		},
		{
			name: "IATA code",
			text: "#LAX",
			want: "Los Angeles International Airport",
		},
		{
			name: "ICAO code",
			text: "##EGLL",
			want: "London Heathrow Airport",
		},
		{
			name: "IATA city",
			text: "*#LHR",
			want: "London",
		},
		{
			name: "ICAO city",
			text: "*##EGLL",
			want: "London",
		},
		{
			name: "inside a sentence",
			text: "Departure: #LAX.",
			want: "Departure: Los Angeles International Airport.",
		},
		{
			name: "several codes",
			text: "#LAX to ##EGLL",
			want: "Los Angeles International Airport to London Heathrow Airport",
		},
		{
			name: "unknown IATA code",
			text: "#XYZ",
			want: "#XYZ",
		},
		{
			name: "unknown city code",
			text: "*#XYZ",
			want: "*#XYZ",
		},
		{
			name: "IATA code after two hashes",
			text: "##LAX",
			want: "##LAX",
		},
		{
			name: "ICAO code after one hash",
			text: "#EGLL",
			want: "#EGLL",
		},
		{
			name: "too many letters",
			text: "#LAXX",
			want: "#LAXX",
		},
		{
			name: "three hashes",
			text: "###EGLL",
			want: "###EGLL",
		},
		{
			name: "lowercase code",
			text: "#lax",
			want: "#lax",
		},
		{
			name: "hash without code",
			text: "Gate # 4",
			want: "Gate # 4",
		},
		{
			name: "hash at the end",
			text: "Gate #",
			want: "Gate #",
		},
		{
			name: "star without hash",
			text: "*LAX",
			want: "*LAX",
		},
		{
			name: "unknown code then known code",
			text: "#XYZ #LAX",
			want: "#XYZ Los Angeles International Airport",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := replaceAirportCodes(tc.text, lookup); got != tc.want {
				t.Errorf("replaceAirportCodes(%q) = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}
