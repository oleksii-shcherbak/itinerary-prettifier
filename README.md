# Itinerary Prettifier

A command line tool that makes flight itineraries human-readable. It converts airport codes, dates and times, and removes extra blank lines.

| Input | Output |
|---|---|
| `#LAX` / `##EGLL` | `Los Angeles International Airport` / `London Heathrow Airport` |
| `D(2007-04-05T12:30-02:00)` | `05 Apr 2007` |
| `T12(2007-04-05T12:30-02:00)` | `12:30PM (-02:00)` |
| `T24(2007-04-06T06:15Z)` | `06:15 (+00:00)` |

Invalid dates and unknown airport codes are left unchanged.

## Setup

Requires [Go](https://go.dev/dl/) 1.27.4 or later. No third-party packages.

```
git clone [https://gitea.kood.tech/oleksiishcherbak/prettifier](https://github.com/oleksii-shcherbak/itinerary-prettifier)
cd prettifier
go test ./...
```

## Usage

```
go run . ./input.txt ./output.txt ./airport-lookup.csv
go run . -h
```

Errors are printed to stderr and exit with code 1 without creating the output file: `Input not found.`, `Airport lookup not found.`, `Airport lookup malformed.`

## Bonus features

- **City names:** `*#LHR` or `*##EGLL` becomes `London`.
- **Any column order** in the airport lookup CSV: columns are found by their header names.
