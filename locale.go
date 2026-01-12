package dateUtilities

import (
	"os"
	"strings"
)

type DateOrder int

const (
	OrderMDY DateOrder = iota // American: MM/DD/YYYY
	OrderDMY                  // European/Australian: DD/MM/YYYY
	OrderYMD                  // ISO 8601: YYYY-MM-DD
)

var americanLocales = map[string]bool{
	"en_US": true,
	"en_PH": true, // Philippines
	"en_CA": true, // Canada (mixed, but often MDY)
}

var dmyRegions = map[string]bool{
	"Australia":   true,
	"Europe":      true,
	"UK":          true,
	"GB":          true,
	"Germany":     true,
	"France":      true,
	"Italy":       true,
	"Spain":       true,
	"Netherlands": true,
	"Belgium":     true,
	"Austria":     true,
	"Switzerland": true,
	"Ireland":     true,
	"NewZealand":  true,
	"India":       true,
	"Brazil":      true,
	"Argentina":   true,
	"Mexico":      true,
}

func DetectSystemLocale() string {
	if lang := os.Getenv("LC_TIME"); lang != "" {
		return normalizeLocale(lang)
	}
	if lang := os.Getenv("LC_ALL"); lang != "" {
		return normalizeLocale(lang)
	}
	if lang := os.Getenv("LANG"); lang != "" {
		return normalizeLocale(lang)
	}
	return "en_US"
}

func normalizeLocale(locale string) string {
	locale = strings.Split(locale, ".")[0]
	locale = strings.ReplaceAll(locale, "-", "_")
	return locale
}

func DateOrderFromLocale(locale string) DateOrder {
	normalized := normalizeLocale(locale)

	if americanLocales[normalized] {
		return OrderMDY
	}

	parts := strings.Split(normalized, "_")
	if len(parts) >= 2 {
		country := strings.ToUpper(parts[1])
		if country == "US" {
			return OrderMDY
		}
	}

	return OrderDMY
}

func DateOrderFromTimezone(tz string) DateOrder {
	parts := strings.Split(tz, "/")
	if len(parts) == 0 {
		return OrderDMY
	}

	region := parts[0]

	if region == "America" {
		if len(parts) > 1 {
			city := parts[1]
			usaCities := map[string]bool{
				"New_York": true, "Los_Angeles": true, "Chicago": true,
				"Denver": true, "Phoenix": true, "Detroit": true,
				"Indianapolis": true, "Anchorage": true, "Honolulu": true,
			}
			if usaCities[city] {
				return OrderMDY
			}
		}
		return OrderDMY
	}

	if region == "Australia" || region == "Europe" || region == "Africa" ||
		region == "Asia" || region == "Atlantic" || region == "Indian" || region == "Pacific" {
		return OrderDMY
	}

	return OrderDMY
}
