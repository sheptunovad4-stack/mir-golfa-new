package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"example.com/go-sqlite-template/internal/parser"
)

func TestRepeatImport(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := NewRepository(db)
	ctx := context.Background()
	item := parser.Tournament{Source: "test", ExternalID: "t1", SourceURL: "https://example.com", CountryCode: "BY", CountryName: "Беларусь", Title: "Учебный турнир", StartDate: "2026-05-01", EndDate: "2026-05-02", Venue: "Учебная площадка", Type: "club"}
	for i := 0; i < 2; i++ {
		if err := r.ImportTournaments(ctx, []parser.Tournament{item}); err != nil {
			t.Fatal(err)
		}
	}
	for _, query := range []string{
		`SELECT COUNT(*) FROM tournaments WHERE title='Учебный турнир'`,
		`SELECT COUNT(*) FROM venues WHERE name='Учебная площадка'`,
		`SELECT COUNT(*) FROM countries WHERE country_code='BY'`,
		`SELECT COUNT(*) FROM tournament_sources WHERE source='test' AND external_id='t1'`,
	} {
		var count int
		if err := db.QueryRow(query).Scan(&count); err != nil || count != 1 {
			t.Fatalf("%s: count=%d, err=%v", query, count, err)
		}
	}
}
