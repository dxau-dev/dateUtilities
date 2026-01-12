package dateUtilities

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var separatorPattern = regexp.MustCompile(`[/\-:]`)

type Parser struct {
	order    DateOrder
	location *time.Location
}

func NewParser(opts ...Option) *Parser {
	p := &Parser{
		order:    DateOrderFromLocale(DetectSystemLocale()),
		location: time.Local,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

type Option func(*Parser)

func WithDateOrder(order DateOrder) Option {
	return func(p *Parser) {
		p.order = order
	}
}

func WithLocale(locale string) Option {
	return func(p *Parser) {
		p.order = DateOrderFromLocale(locale)
	}
}

func WithTimezone(tz string) Option {
	return func(p *Parser) {
		p.order = DateOrderFromTimezone(tz)
		if loc, err := time.LoadLocation(tz); err == nil {
			p.location = loc
		}
	}
}

func WithLocation(loc *time.Location) Option {
	return func(p *Parser) {
		p.location = loc
	}
}

func (p *Parser) Parse(input string) (time.Time, error) {
	input = strings.TrimSpace(input)

	if t, err := p.parseISO8601(input); err == nil {
		return t, nil
	}

	datePart, timePart := p.splitDateTime(input)
	date, err := p.parseDate(datePart)
	if err != nil {
		return time.Time{}, err
	}

	hour, minute, sec := 0, 0, 0
	if timePart != "" {
		hour, minute, sec, err = p.parseTime(timePart)
		if err != nil {
			return time.Time{}, err
		}
	}

	return time.Date(date.year, time.Month(date.month), date.day, hour, minute, sec, 0, p.location), nil
}

func (p *Parser) parseISO8601(input string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04",
		"2006-01-02",
	}

	for _, format := range formats {
		if t, err := time.ParseInLocation(format, input, p.location); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("not ISO 8601 format")
}

type parsedDate struct {
	year, month, day int
}

func (p *Parser) splitDateTime(input string) (string, string) {
	if idx := strings.Index(input, "T"); idx > 0 {
		return input[:idx], input[idx+1:]
	}

	parts := strings.Fields(input)
	if len(parts) >= 2 {
		return parts[0], strings.Join(parts[1:], " ")
	}
	return input, ""
}

func (p *Parser) parseDate(input string) (parsedDate, error) {
	parts := separatorPattern.Split(input, -1)
	if len(parts) != 3 {
		return parsedDate{}, fmt.Errorf("invalid date format: %s", input)
	}

	nums := make([]int, 3)
	for i, part := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return parsedDate{}, fmt.Errorf("invalid number in date: %s", part)
		}
		nums[i] = n
	}

	if nums[0] > 1900 {
		return parsedDate{year: nums[0], month: nums[1], day: nums[2]}, nil
	}

	var year, month, day int
	switch p.order {
	case OrderMDY:
		month, day, year = nums[0], nums[1], nums[2]
	case OrderDMY:
		day, month, year = nums[0], nums[1], nums[2]
	case OrderYMD:
		year, month, day = nums[0], nums[1], nums[2]
	}

	year = normalizeYear(year)

	if err := validateDate(year, month, day); err != nil {
		return parsedDate{}, err
	}

	return parsedDate{year: year, month: month, day: day}, nil
}

func (p *Parser) parseTime(input string) (hour, min, sec int, err error) {
	input = strings.TrimSpace(input)
	input = strings.TrimSuffix(input, "Z")

	if idx := strings.Index(input, "+"); idx > 0 {
		input = input[:idx]
	}
	if idx := strings.Index(input, "-"); idx > 0 && idx > 2 {
		input = input[:idx]
	}

	parts := strings.Split(input, ":")
	if len(parts) < 2 {
		return 0, 0, 0, fmt.Errorf("invalid time format: %s", input)
	}

	hour, err = strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid hour: %s", parts[0])
	}

	min, err = strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid minute: %s", parts[1])
	}

	if len(parts) >= 3 {
		secPart := parts[2]
		if idx := strings.Index(secPart, "."); idx > 0 {
			secPart = secPart[:idx]
		}
		sec, err = strconv.Atoi(strings.TrimSpace(secPart))
		if err != nil {
			return 0, 0, 0, fmt.Errorf("invalid second: %s", parts[2])
		}
	}

	if hour < 0 || hour > 23 {
		return 0, 0, 0, fmt.Errorf("hour out of range: %d", hour)
	}
	if min < 0 || min > 59 {
		return 0, 0, 0, fmt.Errorf("minute out of range: %d", min)
	}
	if sec < 0 || sec > 59 {
		return 0, 0, 0, fmt.Errorf("second out of range: %d", sec)
	}

	return hour, min, sec, nil
}

func normalizeYear(year int) int {
	if year < 100 {
		if year >= 70 {
			return 1900 + year
		}
		return 2000 + year
	}
	return year
}

func validateDate(year, month, day int) error {
	if month < 1 || month > 12 {
		return fmt.Errorf("month out of range: %d", month)
	}
	if day < 1 || day > 31 {
		return fmt.Errorf("day out of range: %d", day)
	}

	daysInMonth := time.Date(year, time.Month(month+1), 0, 0, 0, 0, 0, time.UTC).Day()
	if day > daysInMonth {
		return fmt.Errorf("day %d is invalid for month %d", day, month)
	}

	return nil
}
