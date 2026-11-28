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

// ListExamples — пример чтения таблицы SQLite.
func (r *Repository) ListExamples(ctx context.Context) ([]domain.Example, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, title FROM examples ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Example, 0)
	for rows.Next() {
		var item domain.Example
		if err := rows.Scan(&item.ID, &item.Title); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// TODO: добавьте свои SELECT-запросы.
// План максимум: запросы с JOIN для связанных таблиц.
