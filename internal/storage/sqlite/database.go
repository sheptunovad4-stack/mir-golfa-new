package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// SQL-файлы встраиваются в программу при сборке.
//
//go:embed schema.sql
var schemaSQL string

//go:embed seed.sql
var seedSQL string

// Open создаёт SQLite-файл, таблицы и тестовые записи.
func Open(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("создание папки для БД: %w", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("подключение SQLite: %w", err)
	}

	// В учебном приложении достаточно одного соединения.
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("проверка БД: %w", err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("включение внешних ключей: %w", err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA busy_timeout = 5000"); err != nil {
		db.Close()
		return nil, fmt.Errorf("настройка SQLite: %w", err)
	}

	if err := runScript(ctx, db, schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("schema.sql: %w", err)
	}
	if err := runScript(ctx, db, seedSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("seed.sql: %w", err)
	}
	return db, nil
}

// В SQL-файлах не используйте ';' внутри строковых литералов и комментариев.
func runScript(ctx context.Context, db *sql.DB, script string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, statement := range strings.Split(script, ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" || onlyComments(statement) {
			continue
		}
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("SQL запрос: %w", err)
		}
	}
	return tx.Commit()
}

// Пропускаем части скрипта, состоящие только из комментариев.
func onlyComments(statement string) bool {
	for _, line := range strings.Split(statement, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "--") {
			return false
		}
	}
	return true
}
