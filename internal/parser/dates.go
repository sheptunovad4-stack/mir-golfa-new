package parser

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }

var month = map[string]time.Month{"января": 1, "февраля": 2, "марта": 3, "апреля": 4, "мая": 5, "июня": 6, "июля": 7, "августа": 8, "сентября": 9, "октября": 10, "ноября": 11, "декабря": 12}
var dateRE = regexp.MustCompile(`^(\d{1,2})(?:\s+([а-яё]+))?(?:\s*[-–—]\s*(\d{1,2}))?\s+([а-яё]+)(?:\s+(\d{4}))?$`)

// ParseDates понимает одну дату, диапазон и переход между месяцами.
func ParseDates(raw string, fallbackYear int) (string, string, error) {
	m := dateRE.FindStringSubmatch(strings.ToLower(clean(raw)))
	if m == nil {
		return "", "", fmt.Errorf("неизвестная дата %q", raw)
	}
	year := fallbackYear
	if m[5] != "" {
		year, _ = strconv.Atoi(m[5])
	}
	if year < 1900 || year > 2100 {
		return "", "", fmt.Errorf("нет корректного года: %q", raw)
	}
	a, _ := strconv.Atoi(m[1])
	b := a
	if m[3] != "" {
		b, _ = strconv.Atoi(m[3])
	}
	endMonth, ok := month[m[4]]
	if !ok {
		return "", "", fmt.Errorf("неизвестный месяц %q", m[4])
	}
	startMonth := endMonth
	if m[2] != "" {
		var found bool
		startMonth, found = month[m[2]]
		if !found || m[3] == "" {
			return "", "", fmt.Errorf("неверный диапазон %q", raw)
		}
	}
	startYear := year
	if startMonth > endMonth {
		startYear--
	}
	start := time.Date(startYear, startMonth, a, 0, 0, 0, 0, time.UTC)
	end := time.Date(year, endMonth, b, 0, 0, 0, 0, time.UTC)
	if start.Day() != a || start.Month() != startMonth || end.Day() != b || end.Month() != endMonth || end.Before(start) {
		return "", "", fmt.Errorf("неверная дата %q", raw)
	}
	return start.Format(time.DateOnly), end.Format(time.DateOnly), nil
}
