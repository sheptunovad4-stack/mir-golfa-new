package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"example.com/go-sqlite-template/internal/parser"
)

// ImportTournaments записывает весь календарь одной транзакцией.
func (r *Repository) ImportTournaments(ctx context.Context, items []parser.Tournament) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// По паре «источник + внешний ключ» находим уже сохранённый турнир.
	_, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS tournament_sources (
		source TEXT NOT NULL,
		external_id TEXT NOT NULL,
		source_url TEXT NOT NULL,
		tournament_id INTEGER NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
		PRIMARY KEY (source, external_id)
	)`)
	if err != nil {
		return err
	}
	for _, t := range items {
		if _, err = tx.ExecContext(ctx, `INSERT INTO countries(name_country,country_code) VALUES (?,?) ON CONFLICT(country_code) DO NOTHING`, t.CountryName, t.CountryCode); err != nil {
			return err
		}
		var countryID int64
		if err = tx.QueryRowContext(ctx, `SELECT id FROM countries WHERE country_code=?`, t.CountryCode).Scan(&countryID); err != nil {
			return err
		}
		var venueID any
		if t.Venue != "" {
			if _, err = tx.ExecContext(ctx, `INSERT INTO venues(name,country_id) VALUES (?,?) ON CONFLICT(name,country_id) DO NOTHING`, t.Venue, countryID); err != nil {
				return err
			}
			var id int64
			if err = tx.QueryRowContext(ctx, `SELECT id FROM venues WHERE name=? AND country_id=?`, t.Venue, countryID).Scan(&id); err != nil {
				return err
			}
			venueID = id
		}
		var id int64
		err = tx.QueryRowContext(ctx, `SELECT tournament_id FROM tournament_sources WHERE source=? AND external_id=?`, t.Source, t.ExternalID).Scan(&id)
		switch err {
		case sql.ErrNoRows:
			// Календарь публикует планы, поэтому новый турнир получает статус planned.
			err = tx.QueryRowContext(ctx, `INSERT INTO tournaments(title,start_date,end_date,type,status,venue_id) VALUES (?,?,?,?,'planned',?) RETURNING id`, t.Title, t.StartDate, t.EndDate, t.Type, venueID).Scan(&id)
			if err != nil {
				return fmt.Errorf("турнир %q: %w", t.Title, err)
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO tournament_sources(source,external_id,source_url,tournament_id) VALUES (?,?,?,?)`, t.Source, t.ExternalID, t.SourceURL, id)
		case nil:
			// Статус могли уточнить вручную. Обновляем только поля из календаря.
			_, err = tx.ExecContext(ctx, `UPDATE tournaments SET title=?,start_date=?,end_date=?,type=?,venue_id=? WHERE id=?`, t.Title, t.StartDate, t.EndDate, t.Type, venueID, id)
		}
		if err != nil {
			return fmt.Errorf("турнир %q: %w", t.Title, err)
		}
	}
	return tx.Commit()
}
