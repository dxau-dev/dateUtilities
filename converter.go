package dateUtilities

import (
	"time"
)

type Converter struct {
	parser *Parser
}

func NewConverter(opts ...Option) *Converter {
	return &Converter{
		parser: NewParser(opts...),
	}
}

func (c *Converter) ToUTC(input string) (time.Time, error) {
	t, err := c.parser.Parse(input)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func (c *Converter) ToUTCString(input string) (string, error) {
	t, err := c.ToUTC(input)
	if err != nil {
		return "", err
	}
	return t.Format(time.RFC3339), nil
}

func (c *Converter) FromUTC(utcTime time.Time) time.Time {
	return utcTime.In(c.parser.location)
}

func (c *Converter) FromUTCString(utcString string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, utcString)
	if err != nil {
		t, err = time.Parse(time.RFC3339Nano, utcString)
		if err != nil {
			return time.Time{}, err
		}
	}
	return t.In(c.parser.location), nil
}

func (c *Converter) Parse(input string) (time.Time, error) {
	return c.parser.Parse(input)
}

func ToUTC(t time.Time) time.Time {
	return t.UTC()
}

func ToUTCString(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func FromUTC(utcTime time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.Local
	}
	return utcTime.In(loc)
}

func FromUTCToTimezone(utcTime time.Time, tz string) (time.Time, error) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.Time{}, err
	}
	return utcTime.In(loc), nil
}
