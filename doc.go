// Package dateUtilities provides locale-aware date and time parsing
// with support for American (MM/DD/YYYY) and European/Australian (DD/MM/YYYY)
// date formats, along with UTC conversion utilities.
//
// The package can detect the system's locale or accept explicit configuration
// via locale strings or timezone identifiers like "Australia/Melbourne".
//
// # Basic Usage
//
//	// Using system locale detection
//	parser := dateUtilities.NewParser()
//	t, err := parser.Parse("25/12/2024")
//
//	// With explicit timezone (determines date order)
//	parser := dateUtilities.NewParser(dateUtilities.WithTimezone("Australia/Melbourne"))
//	t, err := parser.Parse("25/12/2024 14:30")
//
//	// With explicit date order
//	parser := dateUtilities.NewParser(dateUtilities.WithDateOrder(dateUtilities.OrderDMY))
//
// # UTC Conversion
//
//	converter := dateUtilities.NewConverter(dateUtilities.WithTimezone("Australia/Melbourne"))
//	utcTime, err := converter.ToUTC("25/12/2024 14:30")
//	utcString, err := converter.ToUTCString("25/12/2024 14:30")
//
// # Supported Formats
//
// Date separators: '/', '-', ':'
//
// Date formats (depending on locale/configuration):
//   - DD/MM/YYYY (European/Australian)
//   - MM/DD/YYYY (American)
//   - YYYY-MM-DD (ISO 8601, auto-detected)
//
// Time formats:
//   - HH:MM
//   - HH:MM:SS
//   - ISO 8601 with timezone
package dateUtilities
