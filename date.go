package garmin

import (
	"encoding/json"
	"fmt"
	"time"
)

const dateLayout = "2006-01-02"

// Date represents a calendar date in YYYY-MM-DD format.
type Date struct {
	t time.Time
}

// NewDate constructs a Date for the given year, month, and day.
func NewDate(year int, month time.Month, day int) Date {
	return Date{t: time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

// DateFromTime truncates t to its calendar Date.
func DateFromTime(t time.Time) Date {
	return NewDate(t.Year(), t.Month(), t.Day())
}

// Today returns the current local calendar Date.
func Today() Date {
	return DateFromTime(time.Now())
}

// ParseDate parses a YYYY-MM-DD calendar date string.
func ParseDate(s string) (Date, error) {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return Date{}, fmt.Errorf("parse date %q: %w", s, err)
	}
	return Date{t: t.UTC()}, nil
}

// String formats the Date as YYYY-MM-DD.
func (d Date) String() string {
	if d.t.IsZero() {
		return ""
	}
	return d.t.Format(dateLayout)
}

// Time returns the Date as midnight UTC time.Time.
func (d Date) Time() time.Time {
	return d.t
}

// IsZero reports whether d is the zero Date.
func (d Date) IsZero() bool {
	return d.t.IsZero()
}

// AddDays returns d shifted by n days.
func (d Date) AddDays(n int) Date {
	return Date{t: d.t.AddDate(0, 0, n)}
}

// Before reports whether d is before other.
func (d Date) Before(other Date) bool {
	return d.t.Before(other.t)
}

// After reports whether d is after other.
func (d Date) After(other Date) bool {
	return d.t.After(other.t)
}

// MarshalJSON implements json.Marshaler.
func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(d.String())
}

// UnmarshalJSON implements json.Unmarshaler.
func (d *Date) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*d = Date{}
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		*d = Date{}
		return nil
	}
	parsed, err := ParseDate(s)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// DateRange is an inclusive [Start, End] calendar date interval.
type DateRange struct {
	Start Date
	End   Date
}

// SplitDateRange splits [start, end] into inclusive chunks of at most maxDays days.
// If maxDays <= 0, it defaults to 28 days (matching Garmin's range caps).
// Returns nil if start is after end or either date is zero.
func SplitDateRange(start, end Date, maxDays int) []DateRange {
	if start.IsZero() || end.IsZero() || start.After(end) {
		return nil
	}
	if maxDays <= 0 {
		maxDays = 28
	}
	var ranges []DateRange
	cur := start
	for !cur.After(end) {
		chunkEnd := cur.AddDays(maxDays - 1)
		if chunkEnd.After(end) {
			chunkEnd = end
		}
		ranges = append(ranges, DateRange{Start: cur, End: chunkEnd})
		cur = chunkEnd.AddDays(1)
	}
	return ranges
}
