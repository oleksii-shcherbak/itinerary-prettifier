package main

import "strings"

// replaceAirportCodes replaces #IATA and ##ICAO codes in text with airport
// names or with city names when the code starts with *. Codes that are
// not in lookup are left unchanged.
func replaceAirportCodes(text string, lookup airportLookup) string {
	var result strings.Builder

	for {
		hash := strings.Index(text, "#")
		if hash == -1 {
			break
		}

		start := hash
		wantCity := hash > 0 && text[hash-1] == '*'
		if wantCity {
			start = hash - 1
		}

		codeStart := hash
		for codeStart < len(text) && text[codeStart] == '#' {
			codeStart++
		}
		end := codeStart
		for end < len(text) && isLetter(text[end]) {
			end++
		}

		result.WriteString(text[:start])
		name, ok := lookupName(lookup, codeStart-hash, text[codeStart:end], wantCity)
		if ok {
			result.WriteString(name)
		} else {
			result.WriteString(text[start:end])
		}

		text = text[end:]
	}

	result.WriteString(text)
	return result.String()
}

// lookupName returns the airport name or city name if wantCity is true
// for a code written after the given number of hash symbols. It returns false
// if the code has the wrong length for its hashes or is not in lookup.
func lookupName(lookup airportLookup, hashes int, code string, wantCity bool) (string, bool) {
	var airports map[string]airport
	switch {
	case hashes == 1 && len(code) == 3:
		airports = lookup.iata
	case hashes == 2 && len(code) == 4:
		airports = lookup.icao
	}

	a, ok := airports[code]
	if !ok {
		return "", false
	}
	if wantCity {
		return a.city, true
	}
	return a.name, true
}

// isLetter checks whether b is an ASCII letter.
func isLetter(b byte) bool {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z'
}
