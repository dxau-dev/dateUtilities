package dateUtilities

import (
	"testing"
)

func TestDateOrderFromLocale(t *testing.T) {
	tests := []struct {
		name     string
		locale   string
		expected DateOrder
	}{
		{"US locale", "en_US", OrderMDY},
		{"US locale with encoding", "en_US.UTF-8", OrderMDY},
		{"Australian locale", "en_AU", OrderDMY},
		{"UK locale", "en_GB", OrderDMY},
		{"German locale", "de_DE", OrderDMY},
		{"French locale", "fr_FR", OrderDMY},
		{"Canadian locale", "en_CA", OrderMDY},
		{"Philippine locale", "en_PH", OrderMDY},
		{"Hyphenated locale", "en-AU", OrderDMY},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DateOrderFromLocale(tt.locale)
			if result != tt.expected {
				t.Errorf("DateOrderFromLocale(%q) = %v, want %v", tt.locale, result, tt.expected)
			}
		})
	}
}

func TestDateOrderFromTimezone(t *testing.T) {
	tests := []struct {
		name     string
		tz       string
		expected DateOrder
	}{
		{"Melbourne", "Australia/Melbourne", OrderDMY},
		{"Sydney", "Australia/Sydney", OrderDMY},
		{"London", "Europe/London", OrderDMY},
		{"Paris", "Europe/Paris", OrderDMY},
		{"New York", "America/New_York", OrderMDY},
		{"Los Angeles", "America/Los_Angeles", OrderMDY},
		{"Chicago", "America/Chicago", OrderMDY},
		{"Mexico City", "America/Mexico_City", OrderDMY},
		{"Sao Paulo", "America/Sao_Paulo", OrderDMY},
		{"Tokyo", "Asia/Tokyo", OrderDMY},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DateOrderFromTimezone(tt.tz)
			if result != tt.expected {
				t.Errorf("DateOrderFromTimezone(%q) = %v, want %v", tt.tz, result, tt.expected)
			}
		})
	}
}

func TestNormalizeLocale(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"en_US.UTF-8", "en_US"},
		{"en-AU", "en_AU"},
		{"de_DE.ISO-8859-1", "de_DE"},
		{"fr_FR", "fr_FR"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := normalizeLocale(tt.input)
			if result != tt.expected {
				t.Errorf("normalizeLocale(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
