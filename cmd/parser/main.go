package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/PuerkitoBio/goquery"

	"example.com/go-sqlite-template/internal/parser"
	"example.com/go-sqlite-template/internal/storage/sqlite"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	source := flag.String("source", "rusgolf", "rusgolf или ingolf")
	htmlPath := flag.String("html", "", "локальная HTML-страница вместо HTTP")
	resultsPath := flag.String("results", "", "согласованная JSON-выгрузка результатов")
	apply := flag.Bool("apply", false, "записать в SQLite (по умолчанию только просмотр)")
	dbPath := flag.String("db", "", "путь к БД (по умолчанию DB_PATH или data/app.db)")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("неожиданный аргумент %q", flag.Arg(0))
	}
	if *htmlPath != "" && *resultsPath != "" {
		return errors.New("выберите один входной файл: -html или -results")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	path := *dbPath
	if path == "" {
		path = os.Getenv("DB_PATH")
	}
	if path == "" {
		path = "data/app.db"
	}
	if *resultsPath != "" {
		return runResults(ctx, *resultsPath, path, *apply)
	}

	var parse func(*goquery.Document) ([]parser.Tournament, error)
	var url string
	switch *source {
	case "rusgolf":
		url = parser.RussiaURL
		parse = parser.ParseRussia
	case "ingolf":
		url = parser.BelarusURL
		parse = parser.ParseBelarus
	default:
		return fmt.Errorf("неизвестный источник: %s", *source)
	}
	var doc *goquery.Document
	var err error
	if *htmlPath != "" {
		f, openErr := os.Open(*htmlPath)
		if openErr != nil {
			return openErr
		}
		defer f.Close()
		doc, err = parser.ReadCalendar(f)
	} else {
		doc, err = parser.Fetch(ctx, url)
	}
	if err != nil {
		return err
	}
	items, err := parse(doc)
	if err != nil {
		return err
	}
	log.Printf("Источник %s: найдено %d турниров", *source, len(items))
	if !*apply {
		return printJSON(items)
	}
	db, err := sqlite.Open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	if err = sqlite.NewRepository(db).ImportTournaments(ctx, items); err != nil {
		return err
	}
	log.Printf("Импорт завершён: %d турниров, БД %s", len(items), path)
	return nil
}

func runResults(ctx context.Context, filename, dbPath string, apply bool) error {
	f, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	const limit = 16 * 1024 * 1024
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return err
	}
	if len(data) > limit {
		return errors.New("JSON превышает 16 MiB")
	}
	results, err := parser.ReadResults(bytes.NewReader(data))
	if err != nil {
		return err
	}
	if !apply {
		return printJSON(results)
	}
	return applyResults(ctx, dbPath, results)
}

func applyResults(ctx context.Context, dbPath string, results parser.ResultsFile) error {
	// TODO: подключи SQLite так же, как при импорте календаря. Добавь в
	// репозиторий метод, который сохранит игроков, участия, раунды и лунки
	// одной транзакцией. Повторный запуск должен обновлять те же записи.
	return errors.New("запись результатов в SQLite предстоит реализовать")
}

func printJSON(value any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}
