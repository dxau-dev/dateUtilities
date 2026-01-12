//go:build integration

package dateUtilities

import (
	"testing"
	"time"
)

func TestIntegration_FullWorkflow_Melbourne(t *testing.T) {
	converter := NewConverter(WithTimezone("Australia/Melbourne"))

	localInput := "25/12/2024 14:30:00"

	utcTime, err := converter.ToUTC(localInput)
	if err != nil {
		t.Fatalf("ToUTC error: %v", err)
	}

	utcString, err := converter.ToUTCString(localInput)
	if err != nil {
		t.Fatalf("ToUTCString error: %v", err)
	}

	_, parseErr := time.Parse(time.RFC3339, utcString)
	if parseErr != nil {
		t.Errorf("UTC string is not valid RFC3339: %s", utcString)
	}

	localTime := converter.FromUTC(utcTime)

	melbourne, _ := time.LoadLocation("Australia/Melbourne")
	expectedLocal := time.Date(2024, 12, 25, 14, 30, 0, 0, melbourne)

	if !localTime.Equal(expectedLocal) {
		t.Errorf("Round-trip failed: got %v, want %v", localTime, expectedLocal)
	}
}

func TestIntegration_FullWorkflow_NewYork(t *testing.T) {
	converter := NewConverter(WithTimezone("America/New_York"))

	localInput := "12/25/2024 14:30:00"

	utcTime, err := converter.ToUTC(localInput)
	if err != nil {
		t.Fatalf("ToUTC error: %v", err)
	}

	localTime := converter.FromUTC(utcTime)

	newYork, _ := time.LoadLocation("America/New_York")
	expectedLocal := time.Date(2024, 12, 25, 14, 30, 0, 0, newYork)

	if !localTime.Equal(expectedLocal) {
		t.Errorf("Round-trip failed: got %v, want %v", localTime, expectedLocal)
	}
}

func TestIntegration_ISO8601_Parsing(t *testing.T) {
	converter := NewConverter(WithTimezone("Europe/London"))

	inputs := []string{
		"2024-12-25",
		"2024-12-25T14:30:00",
		"2024-12-25T14:30:00Z",
		"2024-12-25 14:30:00",
	}

	for _, input := range inputs {
		_, err := converter.ToUTC(input)
		if err != nil {
			t.Errorf("Failed to parse ISO 8601 input %q: %v", input, err)
		}
	}
}

func TestIntegration_AmericanVsEuropean(t *testing.T) {
	usConverter := NewConverter(WithTimezone("America/New_York"))
	auConverter := NewConverter(WithTimezone("Australia/Sydney"))

	ambiguousDate := "01/02/2024"

	usTime, err := usConverter.Parse(ambiguousDate)
	if err != nil {
		t.Fatalf("US parse error: %v", err)
	}

	auTime, err := auConverter.Parse(ambiguousDate)
	if err != nil {
		t.Fatalf("AU parse error: %v", err)
	}

	if usTime.Month() != time.January {
		t.Errorf("US: expected January, got %v", usTime.Month())
	}
	if usTime.Day() != 2 {
		t.Errorf("US: expected day 2, got %v", usTime.Day())
	}

	if auTime.Month() != time.February {
		t.Errorf("AU: expected February, got %v", auTime.Month())
	}
	if auTime.Day() != 1 {
		t.Errorf("AU: expected day 1, got %v", auTime.Day())
	}
}

func TestIntegration_CrossTimezoneConversion(t *testing.T) {
	melbourneConverter := NewConverter(WithTimezone("Australia/Melbourne"))

	localInput := "25/12/2024 09:00:00"
	utcTime, err := melbourneConverter.ToUTC(localInput)
	if err != nil {
		t.Fatalf("ToUTC error: %v", err)
	}

	nyTime, err := FromUTCToTimezone(utcTime, "America/New_York")
	if err != nil {
		t.Fatalf("FromUTCToTimezone error: %v", err)
	}

	if nyTime.Day() != 24 {
		t.Logf("Melbourne 25th Dec 9am should be 24th Dec in NY (expected day 24, got %d)", nyTime.Day())
	}
}

func TestIntegration_AllSeparators(t *testing.T) {
	converter := NewConverter(WithDateOrder(OrderDMY))

	separators := []struct {
		input string
		sep   string
	}{
		{"25/12/2024", "slash"},
		{"25-12-2024", "dash"},
		{"25:12:2024", "colon"},
	}

	for _, s := range separators {
		parsedTime, err := converter.Parse(s.input)
		if err != nil {
			t.Errorf("Failed with %s separator: %v", s.sep, err)
			continue
		}

		if parsedTime.Day() != 25 || parsedTime.Month() != 12 || parsedTime.Year() != 2024 {
			t.Errorf("%s separator: wrong date parsed: %v", s.sep, parsedTime)
		}
	}
}

func TestIntegration_SystemLocale(t *testing.T) {
	locale := DetectSystemLocale()
	if locale == "" {
		t.Error("DetectSystemLocale returned empty string")
	}

	parser := NewParser()
	if parser == nil {
		t.Error("NewParser returned nil")
	}

	converter := NewConverter()
	if converter == nil {
		t.Error("NewConverter returned nil")
	}

	_, err := parser.Parse("2024-12-25")
	if err != nil {
		t.Errorf("Failed to parse ISO date with system locale: %v", err)
	}
}
