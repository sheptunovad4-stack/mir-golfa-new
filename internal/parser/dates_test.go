package parser

import "testing"

func TestParseDates(t *testing.T) {
	for _, tc := range []struct {
		raw, start, end string
		year            int
	}{
		{"8-11 апреля", "2026-04-08", "2026-04-11", 2026},
		{"31 мая – 6 июня", "2026-05-31", "2026-06-06", 2026},
		{"18–19 апреля 2026", "2026-04-18", "2026-04-19", 0},
		{"14 мая", "2026-05-14", "2026-05-14", 2026},
	} {
		a, b, e := ParseDates(tc.raw, tc.year)
		if e != nil || a != tc.start || b != tc.end {
			t.Errorf("%q: %s %s %v", tc.raw, a, b, e)
		}
	}
	for _, s := range []string{"31 февраля", "19–18 апреля", "10–11 абракадабря"} {
		if _, _, err := ParseDates(s, 2026); err == nil {
			t.Errorf("принята неверная дата %q", s)
		}
	}
}
