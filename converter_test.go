package dateUtilities

import (
	"testing"
	"time"
)

func TestConverterToUTC(t *testing.T) {
	melbourne, _ := time.LoadLocation("Australia/Melbourne")
	converter := NewConverter(WithTimezone("Australia/Melbourne"))

	input := "25/12/2024 14:30"
	result, err := converter.ToUTC(input)
	if err != nil {
		t.Fatalf("ToUTC(%q) error = %v", input, err)
	}

	localTime := time.Date(2024, 12, 25, 14, 30, 0, 0, melbourne)
	expected := localTime.UTC()

	if !result.Equal(expected) {
		t.Errorf("ToUTC(%q) = %v, want %v", input, result, expected)
	}
}

func TestConverterToUTCString(t *testing.T) {
	converter := NewConverter(WithTimezone("Australia/Melbourne"))

	input := "25/12/2024 14:30"
	result, err := converter.ToUTCString(input)
	if err != nil {
		t.Fatalf("ToUTCString(%q) error = %v", input, err)
	}

	_, parseErr := time.Parse(time.RFC3339, result)
	if parseErr != nil {
		t.Errorf("ToUTCString result is not valid RFC3339: %q", result)
	}
}

func TestConverterFromUTC(t *testing.T) {
	melbourne, _ := time.LoadLocation("Australia/Melbourne")
	converter := NewConverter(WithTimezone("Australia/Melbourne"))

	utcTime := time.Date(2024, 12, 25, 3, 30, 0, 0, time.UTC)
	result := converter.FromUTC(utcTime)

	expected := utcTime.In(melbourne)
	if !result.Equal(expected) {
		t.Errorf("FromUTC() = %v, want %v", result, expected)
	}
}

func TestConverterFromUTCString(t *testing.T) {
	melbourne, _ := time.LoadLocation("Australia/Melbourne")
	converter := NewConverter(WithTimezone("Australia/Melbourne"))

	utcString := "2024-12-25T03:30:00Z"
	result, err := converter.FromUTCString(utcString)
	if err != nil {
		t.Fatalf("FromUTCString(%q) error = %v", utcString, err)
	}

	expected := time.Date(2024, 12, 25, 3, 30, 0, 0, time.UTC).In(melbourne)
	if !result.Equal(expected) {
		t.Errorf("FromUTCString(%q) = %v, want %v", utcString, result, expected)
	}
}

func TestToUTC(t *testing.T) {
	melbourne, _ := time.LoadLocation("Australia/Melbourne")
	localTime := time.Date(2024, 12, 25, 14, 30, 0, 0, melbourne)

	result := ToUTC(localTime)

	if result.Location() != time.UTC {
		t.Errorf("ToUTC result location = %v, want UTC", result.Location())
	}
	if !result.Equal(localTime) {
		t.Errorf("ToUTC times not equal")
	}
}

func TestToUTCString(t *testing.T) {
	utcTime := time.Date(2024, 12, 25, 3, 30, 0, 0, time.UTC)
	result := ToUTCString(utcTime)

	expected := "2024-12-25T03:30:00Z"
	if result != expected {
		t.Errorf("ToUTCString() = %q, want %q", result, expected)
	}
}

func TestFromUTC(t *testing.T) {
	melbourne, _ := time.LoadLocation("Australia/Melbourne")
	utcTime := time.Date(2024, 12, 25, 3, 30, 0, 0, time.UTC)

	result := FromUTC(utcTime, melbourne)

	if result.Location() != melbourne {
		t.Errorf("FromUTC result location = %v, want Melbourne", result.Location())
	}
	if !result.Equal(utcTime) {
		t.Errorf("FromUTC times not equal")
	}
}

func TestFromUTCToTimezone(t *testing.T) {
	utcTime := time.Date(2024, 12, 25, 3, 30, 0, 0, time.UTC)

	result, err := FromUTCToTimezone(utcTime, "Australia/Melbourne")
	if err != nil {
		t.Fatalf("FromUTCToTimezone error = %v", err)
	}

	melbourne, _ := time.LoadLocation("Australia/Melbourne")
	if result.Location().String() != melbourne.String() {
		t.Errorf("FromUTCToTimezone result location = %v, want Melbourne", result.Location())
	}
}

func TestFromUTCToTimezone_InvalidTZ(t *testing.T) {
	utcTime := time.Date(2024, 12, 25, 3, 30, 0, 0, time.UTC)

	_, err := FromUTCToTimezone(utcTime, "Invalid/Timezone")
	if err == nil {
		t.Error("FromUTCToTimezone expected error for invalid timezone")
	}
}
