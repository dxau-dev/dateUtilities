package dateUtilities

import (
	"testing"
	"time"
)

func TestParserParse_ISO8601(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name     string
		input    string
		expected time.Time
	}{
		{"ISO date only", "2024-12-25", time.Date(2024, 12, 25, 0, 0, 0, 0, time.Local)},
		{"ISO with time", "2024-12-25T14:30:00", time.Date(2024, 12, 25, 14, 30, 0, 0, time.Local)},
		{"ISO with space", "2024-12-25 14:30:00", time.Date(2024, 12, 25, 14, 30, 0, 0, time.Local)},
		{"ISO short time", "2024-12-25T14:30", time.Date(2024, 12, 25, 14, 30, 0, 0, time.Local)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.input, err)
			}
			if !result.Equal(tt.expected) {
				t.Errorf("Parse(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestParserParse_American(t *testing.T) {
	parser := NewParser(WithDateOrder(OrderMDY))

	tests := []struct {
		name     string
		input    string
		expected time.Time
	}{
		{"slash separator", "12/25/2024", time.Date(2024, 12, 25, 0, 0, 0, 0, time.Local)},
		{"dash separator", "12-25-2024", time.Date(2024, 12, 25, 0, 0, 0, 0, time.Local)},
		{"with time", "12/25/2024 14:30", time.Date(2024, 12, 25, 14, 30, 0, 0, time.Local)},
		{"with seconds", "12/25/2024 14:30:45", time.Date(2024, 12, 25, 14, 30, 45, 0, time.Local)},
		{"two digit year", "12/25/24", time.Date(2024, 12, 25, 0, 0, 0, 0, time.Local)},
		{"old two digit year", "12/25/99", time.Date(1999, 12, 25, 0, 0, 0, 0, time.Local)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.input, err)
			}
			if !result.Equal(tt.expected) {
				t.Errorf("Parse(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestParserParse_European(t *testing.T) {
	parser := NewParser(WithDateOrder(OrderDMY))

	tests := []struct {
		name     string
		input    string
		expected time.Time
	}{
		{"slash separator", "25/12/2024", time.Date(2024, 12, 25, 0, 0, 0, 0, time.Local)},
		{"dash separator", "25-12-2024", time.Date(2024, 12, 25, 0, 0, 0, 0, time.Local)},
		{"with time", "25/12/2024 14:30", time.Date(2024, 12, 25, 14, 30, 0, 0, time.Local)},
		{"with seconds", "25/12/2024 14:30:45", time.Date(2024, 12, 25, 14, 30, 45, 0, time.Local)},
		{"two digit year", "25/12/24", time.Date(2024, 12, 25, 0, 0, 0, 0, time.Local)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.input, err)
			}
			if !result.Equal(tt.expected) {
				t.Errorf("Parse(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestParserParse_WithTimezone(t *testing.T) {
	melbourne, _ := time.LoadLocation("Australia/Melbourne")
	parser := NewParser(WithTimezone("Australia/Melbourne"))

	result, err := parser.Parse("25/12/2024 14:30")
	if err != nil {
		t.Fatalf("Parse error = %v", err)
	}

	expected := time.Date(2024, 12, 25, 14, 30, 0, 0, melbourne)
	if !result.Equal(expected) {
		t.Errorf("Parse() = %v, want %v", result, expected)
	}
}

func TestParserParse_Errors(t *testing.T) {
	parser := NewParser(WithDateOrder(OrderDMY))

	tests := []struct {
		name  string
		input string
	}{
		{"invalid format", "not a date"},
		{"incomplete date", "25/12"},
		{"invalid day", "32/12/2024"},
		{"invalid month", "25/13/2024"},
		{"invalid day for month", "31/02/2024"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parser.Parse(tt.input)
			if err == nil {
				t.Errorf("Parse(%q) expected error, got nil", tt.input)
			}
		})
	}
}

func TestParserParse_Separators(t *testing.T) {
	parser := NewParser(WithDateOrder(OrderDMY))

	tests := []struct {
		name  string
		input string
	}{
		{"slash", "25/12/2024"},
		{"dash", "25-12-2024"},
		{"colon", "25:12:2024"},
	}

	expected := time.Date(2024, 12, 25, 0, 0, 0, 0, time.Local)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.input, err)
			}
			if !result.Equal(expected) {
				t.Errorf("Parse(%q) = %v, want %v", tt.input, result, expected)
			}
		})
	}
}

func TestWithLocale(t *testing.T) {
	usParser := NewParser(WithLocale("en_US"))
	auParser := NewParser(WithLocale("en_AU"))

	input := "01/02/2024"

	usResult, _ := usParser.Parse(input)
	auResult, _ := auParser.Parse(input)

	usExpected := time.Date(2024, 1, 2, 0, 0, 0, 0, time.Local)
	auExpected := time.Date(2024, 2, 1, 0, 0, 0, 0, time.Local)

	if !usResult.Equal(usExpected) {
		t.Errorf("US parser: Parse(%q) = %v, want %v", input, usResult, usExpected)
	}
	if !auResult.Equal(auExpected) {
		t.Errorf("AU parser: Parse(%q) = %v, want %v", input, auResult, auExpected)
	}
}
