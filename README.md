# Go + SQLite — учебный шаблон

Сервер на `localhost:8080`, веб-интерфейс, локальная SQLite-база и JSON API. Требуется **Go 1.23+**.

## Запуск (Windows, VS Code → Terminal → PowerShell)

```powershell
go mod tidy
go run ./cmd/server
```

Откройте в браузере:

- http://localhost:8080/health — сервер работает;
- http://localhost:8080/ — сайт «Мир гольфа»;
- http://localhost:8080/api/tournaments — турниры из SQLite.

Остановить сервер: **Ctrl+C**. Файл базы автоматически появится в `data/app.db`.

## Парсер календарей

[Запуск, устройство парсера и задания для ученика](README_PARSER.md).

## Где что писать

| Файл | Назначение |
|---|---|
| `internal/storage/sqlite/schema.sql` | `CREATE TABLE`, внешние ключи, индексы |
| `internal/storage/sqlite/seed.sql` | Тестовые `INSERT` |
| `internal/domain/golf.go` | Go-структуры для данных |
| `internal/storage/sqlite/repository.go` | SQL-запросы `SELECT`, `JOIN` |
| `internal/application/service.go` | Методы сервиса и интерфейс репозитория |
| `internal/transport/httpapi/handler.go` | HTTP-маршруты и JSON |

`cmd/server/main.go` и `internal/storage/sqlite/database.go` **уже настроены — не меняйте**.

Пример `examples` можно удалить, когда добавите свои таблицы и маршруты. Если поменяли существующую схему таблиц, остановите сервер и удалите `data/app.db`: при следующем запуске база будет создана заново (все прежние данные пропадут).

**Домашнее задание:** [hw3.md](./hw3.md).
