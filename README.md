# dateUtilities

A Go module for locale-aware date/time parsing with support for American (MM/DD/YYYY) and European/Australian (DD/MM/YYYY) formats, plus UTC conversion utilities.

## Installation

```bash
go get github.com/dxau-dev/dateUtilities
```

## Features

- **Locale-aware parsing**: Automatically detects system locale or accepts explicit configuration
- **Multiple date formats**: American (MM/DD/YYYY), European/Australian (DD/MM/YYYY), ISO 8601 (YYYY-MM-DD)
- **Flexible separators**: Supports `/`, `-`, and `:` as date separators
- **Time support**: Parses date+time strings (HH:MM, HH:MM:SS)
- **UTC conversion**: Convert to/from UTC with ISO 8601 output
- **Timezone support**: Configure via timezone identifiers like `Australia/Melbourne`

## Usage

### Basic Parsing

```go
import "github.com/dxau-dev/dateUtilities"

// Auto-detect system locale
parser := dateUtilities.NewParser()
t, err := parser.Parse("25/12/2024")

// With explicit timezone (determines date order)
parser := dateUtilities.NewParser(dateUtilities.WithTimezone("Australia/Melbourne"))
t, err := parser.Parse("25/12/2024 14:30")

// With explicit date order
parser := dateUtilities.NewParser(dateUtilities.WithDateOrder(dateUtilities.OrderMDY))
t, err := parser.Parse("12/25/2024")

// With locale string
parser := dateUtilities.NewParser(dateUtilities.WithLocale("en_AU"))
```

### UTC Conversion

```go
converter := dateUtilities.NewConverter(dateUtilities.WithTimezone("Australia/Melbourne"))

// Parse and convert to UTC
utcTime, err := converter.ToUTC("25/12/2024 14:30")

// Get UTC as ISO 8601 string
utcString, err := converter.ToUTCString("25/12/2024 14:30")
// Output: "2024-12-25T03:30:00Z"

// Convert from UTC back to local timezone
localTime := converter.FromUTC(utcTime)

// Convert from UTC string
localTime, err := converter.FromUTCString("2024-12-25T03:30:00Z")
```

### Standalone Functions

```go
// Convert any time.Time to UTC
utcTime := dateUtilities.ToUTC(someTime)

// Get UTC as string
utcString := dateUtilities.ToUTCString(someTime)

// Convert UTC to specific timezone
localTime, err := dateUtilities.FromUTCToTimezone(utcTime, "America/New_York")
```

## Date Order

| Configuration | Format | Example |
|--------------|--------|---------|
| `OrderMDY` | MM/DD/YYYY | 12/25/2024 (American) |
| `OrderDMY` | DD/MM/YYYY | 25/12/2024 (European/Australian) |
| `OrderYMD` | YYYY-MM-DD | 2024-12-25 (ISO 8601) |

ISO 8601 format is automatically detected regardless of configuration.

## Supported Input Formats

**Dates:**
- `25/12/2024`, `25-12-2024`, `25:12:2024`
- `12/25/2024`, `12-25-2024` (American)
- `2024-12-25` (ISO 8601, auto-detected)
- Two-digit years: `25/12/24` → 2024, `25/12/99` → 1999

**Date + Time:**
- `25/12/2024 14:30`
- `25/12/2024 14:30:45`
- `2024-12-25T14:30:00`
- `2024-12-25T14:30:00Z`

## Testing

```bash
# Run unit tests
go test ./...

# Run integration tests
go test -tags=integration ./...
```

## License

MIT
