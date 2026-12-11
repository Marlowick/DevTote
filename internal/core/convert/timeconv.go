// Package convert changes one representation of a value into another: a time
// in its several forms, text in base64, JSON as TOML.
//
// It is the logic behind the editor's conversion tools: no window, only a
// value in and the value out.
package convert

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// TimeForm is one way a moment can be written.
type TimeForm struct {
	// Name says what the form is, as a person reads it.
	Name string
	// Value is the moment written that way.
	Value string
}

// Times writes a moment in every form the tool shows, from what a person
// typed: a Unix timestamp in seconds or milliseconds, an ISO 8601 date, or a
// date as a person writes one.
//
// It returns what each form is, and the moment itself, which the calendar
// around the list shows.
func Times(input string) ([]TimeForm, time.Time, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, time.Time{}, nil
	}
	t, err := parseTime(input)
	if err != nil {
		return nil, time.Time{}, err
	}
	local := t.Local()
	forms := []TimeForm{
		{Name: "Unix (s)", Value: strconv.FormatInt(t.Unix(), 10)},
		{Name: "Unix (ms)", Value: strconv.FormatInt(t.UnixMilli(), 10)},
		{Name: "ISO 8601", Value: t.UTC().Format(time.RFC3339)},
		{Name: "Local", Value: local.Format("2006-01-02 15:04:05 -0700")},
		{Name: "UTC", Value: t.UTC().Format("2006-01-02 15:04:05")},
		{Name: "RFC 1123", Value: t.UTC().Format(time.RFC1123)},
		{Name: "Date", Value: local.Format("2006-01-02")},
		{Name: "Time", Value: local.Format("15:04:05")},
		{Name: "Weekday", Value: local.Format("Monday")},
		{Name: "Relative", Value: relative(time.Now(), t)},
	}
	return forms, t, nil
}

// parseTime reads a moment from what a person typed: a number is a Unix
// timestamp, in seconds or in milliseconds, decided by how many digits it
// has; anything else is read as a date.
func parseTime(input string) (time.Time, error) {
	if n, err := strconv.ParseInt(input, 10, 64); err == nil {
		// A timestamp in milliseconds is thirteen digits, one in seconds
		// ten: the count decides, which is what a person pasting either
		// expects.
		switch {
		case len(input) >= 13:
			return time.UnixMilli(n), nil
		default:
			return time.Unix(n, 0), nil
		}
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02",
		time.RFC1123,
		time.RFC1123Z,
		time.ANSIC,
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, input, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("%q is not a time: give a timestamp, or a date as 2006-01-02", input)
}

// relative says how long ago a moment was, or how far ahead it is, in the
// words a person uses.
func relative(now, t time.Time) string {
	d := now.Sub(t)
	ahead := d < 0
	if ahead {
		d = -d
	}
	var s string
	switch {
	case d < time.Minute:
		s = "less than a minute"
	case d < time.Hour:
		s = plural(int(d.Minutes()), "minute")
	case d < 24*time.Hour:
		s = plural(int(d.Hours()), "hour")
	case d < 30*24*time.Hour:
		s = plural(int(d.Hours()/24), "day")
	case d < 365*24*time.Hour:
		s = plural(int(d.Hours()/(24*30)), "month")
	default:
		s = plural(int(d.Hours()/(24*365)), "year")
	}
	if ahead {
		return "in " + s
	}
	return s + " ago"
}

// plural writes a count with its noun, in the singular for one.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}
