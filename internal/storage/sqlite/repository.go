package sqlite

import (
	"context"
	"database/sql"

	"example.com/go-sqlite-template/internal/domain"
)

// Repository — реализация контракта application.Repository.
// Все SQL SELECT-запросы пишем здесь, не в HTTP-обработчиках.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// ListNews — пример чтения таблицы SQLite.
func (r *Repository) ListNews(ctx context.Context) ([]domain.News, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, title, summary, published_at, tournament_id, COALESCE(source_url, '') 
		FROM news
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.News, 0)
	for rows.Next() {
		var item domain.News
		if err := rows.Scan(&item.ID, &item.Title, &item.Summary, &item.PublishedAt, &item.TournamentId, &item.SourceUrl); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// TODO: добавьте свои SELECT-запросы.
// План максимум: запросы с JOIN для связанных таблиц.
