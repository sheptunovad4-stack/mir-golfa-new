package parser

import (
	"os"
	"strings"
	"testing"
)

func TestRussia(t *testing.T) {
	f, err := os.Open("../../parser-examples/calendar.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	doc, err := ReadCalendar(f)
	if err != nil {
		t.Fatal(err)
	}
	items, err := ParseRussia(doc)
	if err != nil || len(items) != 1 {
		t.Fatalf("турниры: %+v, ошибка: %v", items, err)
	}
	item := items[0]
	if item.StartDate != "2026-05-31" || item.EndDate != "2026-06-06" ||
		item.Type != "regional" || item.Title != "Демонстрационный кубок" ||
		item.Venue != "Учебный гольф-клуб" {
		t.Fatal(item)
	}
}

func TestEmptyPage(t *testing.T) {
	doc, err := ReadCalendar(strings.NewReader("<html><body>Access denied</body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseRussia(doc); err == nil {
		t.Fatal("ожидалась ошибка, если на странице нет календаря")
	}
}
