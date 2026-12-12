# Go + SQLite — учебный шаблон

Сервер на `localhost:8080`, локальная SQLite-база и JSON API. Без HTML и дополнительных веб-фреймворков. Требуется **Go 1.23+**.

## Запуск (Windows, VS Code → Terminal → PowerShell)

```powershell
go mod tidy
go run ./cmd/server
```

Откройте в браузере:

- http://localhost:8080/health — сервер работает;
- http://localhost:8080/api/examples — два примера из SQLite.

Остановить сервер: **Ctrl+C**. Файл базы автоматически появится в `data/app.db`.

## Где что писать

| Файл | Назначение |
|---|---|
| `internal/storage/sqlite/schema.sql` | `CREATE TABLE`, внешние ключи, индексы |
| `internal/storage/sqlite/seed.sql` | Тестовые `INSERT` |
| `internal/domain/example.go` | Go-структуры для данных |
| `internal/storage/sqlite/repository.go` | SQL-запросы `SELECT`, `JOIN` |
| `internal/application/service.go` | Методы сервиса и интерфейс репозитория |
| `internal/transport/httpapi/handler.go` | HTTP-маршруты и JSON |

`cmd/server/main.go` и `internal/storage/sqlite/database.go` **уже настроены — не меняйте**.

Пример `examples` можно удалить, когда добавите свои таблицы и маршруты. Если поменяли существующую схему таблиц, остановите сервер и удалите `data/app.db`: при следующем запуске база будет создана заново (все прежние данные пропадут).

**Домашнее задание:** [hw3.md](./hw3.md), [hw4.md](./hw4.md).

## Веб-интерфейс (HW4)

Тот же Go-сервер отдаёт страницу из папки `web/`: откройте http://localhost:8080 после `go run ./cmd/server`. Описание API в JSON переехало на http://localhost:8080/api/.

Страницы (навигация через адрес `#/...`, без перезагрузки):
- **Турниры** (`#/tournaments`): карточки с поиском и фильтром по статусу; по клику открывается турнир (`#/tournaments/{id}`) с участниками и результатами по раундам.
- **Игроки** (`#/players`): таблица со статистикой и поиском; по клику открывается игрок (`#/players/{id}`) с результатами по лункам.
- **Новости** (`#/news`): список новостей с названием турнира и поиском.

Все данные приходят из SQLite через запросы с `JOIN` (адреса в `GET /api/`). У страниц есть состояния «Загрузка…», «Нет записей» и «Ошибка загрузки».

