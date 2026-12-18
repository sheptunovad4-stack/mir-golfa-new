package parser

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

const RussiaURL = "https://www.rusgolf.ru/ru/contests/tournament-calendar"
const BelarusURL = "https://ingolf.by/turniryi/kalendarnyij-plan-na-2026"

type Tournament struct {
	Source      string `json:"source"`
	ExternalID  string `json:"external_id"`
	SourceURL   string `json:"source_url"`
	CountryCode string `json:"country_code"`
	CountryName string `json:"country_name"`
	Title       string `json:"title"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Venue       string `json:"venue"`
	Type        string `json:"type"`
}

// Fetch загружает календарь с ограничением по времени и размеру ответа.
func Fetch(ctx context.Context, address string) (*goquery.Document, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MirGolfaStudentProject/1.0")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", res.StatusCode, address)
	}
	return ReadCalendar(res.Body)
}

func ReadCalendar(r io.Reader) (*goquery.Document, error) {
	const limit = 8 * 1024 * 1024
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, fmt.Errorf("HTML превышает 8 MiB")
	}
	return goquery.NewDocumentFromReader(strings.NewReader(string(data)))
}

var yearRE = regexp.MustCompile(`Календарь соревнований на\s+(\d{4})\s+год`)

func item(source, address, code, country, title, venue, start, end, kind string) Tournament {
	// В строке HTML-таблицы нет ID турнира. Пока ключ строится из даты и названия.
	// Если турнир перенесли или переименовали, записи придётся сверить вручную.
	return Tournament{Source: source, ExternalID: start + "|" + strings.ToLower(clean(title)), SourceURL: address, CountryCode: code, CountryName: country, Title: clean(title), StartDate: start, EndDate: end, Venue: clean(venue), Type: kind}
}

func miniGolf(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "мини-гольф") || strings.Contains(s, "мини–гольф") || strings.Contains(s, "мини гольф")
}

// Переносы <br> разделяют дату, площадку и название внутри одной ячейки.
func textLines(n *html.Node) []string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style" || n.Data == "noscript") {
			return
		}
		block := false
		if n.Type == html.ElementNode {
			switch n.Data {
			case "div", "p", "article", "section", "li", "tr", "td", "th", "h1", "h2", "h3", "h4", "br", "header", "footer":
				block = true
			}
		}
		if block {
			b.WriteByte('\n')
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		if block {
			b.WriteByte('\n')
		}
	}
	walk(n)
	var lines []string
	for _, line := range strings.Split(b.String(), "\n") {
		if s := clean(line); s != "" {
			lines = append(lines, s)
		}
	}
	return lines
}

// ParseRussia читает строки календарной таблицы RusGolf.
func ParseRussia(doc *goquery.Document) ([]Tournament, error) {
	calendar := doc.Find(".tournament-calendar")
	heading := yearRE.FindStringSubmatch(clean(calendar.Find("h1").Text()))
	if heading == nil {
		return nil, fmt.Errorf("rusgolf: не найден заголовок календаря с годом")
	}
	year, _ := strconv.Atoi(heading[1])
	var tournaments []Tournament
	for i, row := range calendar.Find("table tbody tr").EachIter() {
		cells := row.ChildrenFiltered("td")
		if cells.Length() != 3 {
			return nil, fmt.Errorf("rusgolf: строка %d: ожидались ячейки турнира, статуса и организатора", i+1)
		}
		fields := textLines(cells.Get(0))
		if len(fields) < 3 {
			return nil, fmt.Errorf("rusgolf: строка %d: ожидались дата, площадка и название", i+1)
		}
		title := strings.Join(fields[2:], " ")
		if miniGolf(title) {
			continue
		}
		start, end, err := ParseDates(fields[0], year)
		if err != nil {
			return nil, fmt.Errorf("rusgolf: строка %d, турнир %q: %w", i+1, title, err)
		}
		kind := ""
		status := textLines(cells.Get(1))
		if len(status) == 2 && status[0] == "Статус" && status[1] == "РС" {
			kind = "regional"
		}
		tournaments = append(tournaments, item("rusgolf", RussiaURL, "RU", "Россия", title, fields[1], start, end, kind))
	}
	return checked(tournaments, "rusgolf")
}

func checked(items []Tournament, source string) ([]Tournament, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("%s: не найдено турниров, возможно изменилась разметка или доступ ограничен", source)
	}
	seen := map[string]bool{}
	for _, t := range items {
		if seen[t.ExternalID] {
			return nil, fmt.Errorf("%s: повтор ключа %s", source, t.ExternalID)
		}
		seen[t.ExternalID] = true
	}
	return items, nil
}
