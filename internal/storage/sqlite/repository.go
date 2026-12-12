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

// ListNews — получение списка новостей.
func (r *Repository) ListNews(ctx context.Context) ([]domain.News, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, title, summary,
		       COALESCE(published_at, ''),
		       COALESCE(tournament_id, 0),
		       COALESCE(source_url, '')
		FROM news
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.News, 0)
	for rows.Next() {
		var item domain.News
		if err := rows.Scan(
			&item.ID,
			&item.Title,
			&item.Summary,
			&item.PublishedAt,
			&item.TournamentId,
			&item.SourceUrl,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListTournaments — получение списка турниров.
func (r *Repository) ListTournaments(ctx context.Context) ([]domain.Tournaments, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, title,
		       COALESCE(start_date, ''),
		       COALESCE(end_date, ''),
		       type, status,
		       COALESCE(venue_id, 0)
		FROM tournaments
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Tournaments, 0)
	for rows.Next() {
		var item domain.Tournaments
		if err := rows.Scan(
			&item.ID,
			&item.Title,
			&item.StartDate,
			&item.EndDate,
			&item.Type,
			&item.Status,
			&item.VenueId,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListPlayers — получение списка игроков.
func (r *Repository) ListPlayers(ctx context.Context) ([]domain.Players, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, first_name, last_name,
		       COALESCE(middle_name, ''),
		       COALESCE(birth_date, '')
		FROM players
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Players, 0)
	for rows.Next() {
		var item domain.Players
		if err := rows.Scan(
			&item.ID,
			&item.FirstName,
			&item.LastName,
			&item.MiddleName,
			&item.BirthDate,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListVenues — получение списка мест проведения турниров.
func (r *Repository) ListVenues(ctx context.Context) ([]domain.Venues, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name,
		       COALESCE(country_id, 0),
		       COALESCE(city, ''),
		       COALESCE(address, ''),
		       COALESCE(website, '')
		FROM venues
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Venues, 0)
	for rows.Next() {
		var item domain.Venues
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.CountryId,
			&item.City,
			&item.Address,
			&item.Website,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListCountries — получение списка стран.
func (r *Repository) ListCountries(ctx context.Context) ([]domain.Countries, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name_country,
		       COALESCE(country_code, '')
		FROM countries
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Countries, 0)
	for rows.Next() {
		var item domain.Countries
		if err := rows.Scan(
			&item.ID,
			&item.NameCountry,
			&item.CountryCode,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListParticipations — получение списка участников турниров.
func (r *Repository) ListParticipations(ctx context.Context) ([]domain.Participations, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tournament_id, player_id,
		       COALESCE(category, ''),
		       COALESCE(handicap, 0)
		FROM participations
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Participations, 0)
	for rows.Next() {
		var item domain.Participations
		if err := rows.Scan(
			&item.ID,
			&item.TournamentId,
			&item.PlayerId,
			&item.Category,
			&item.Handicap,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListRounds — получение списка раундов.
func (r *Repository) ListRounds(ctx context.Context) ([]domain.Rounds, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, participation_id, round_number,
		       COALESCE(total_score, 0),
		       COALESCE(score_to_par, 0)
		FROM rounds
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Rounds, 0)
	for rows.Next() {
		var item domain.Rounds
		if err := rows.Scan(
			&item.ID,
			&item.ParticipationId,
			&item.RoundNumber,
			&item.TotalScore,
			&item.ScoreToPar,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListResultsByHole — получение результатов по лункам.
func (r *Repository) ListResultsByHole(ctx context.Context) ([]domain.ResultsByHole, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, par, hole_number, shots, round_id
		FROM results_by_hole
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.ResultsByHole, 0)
	for rows.Next() {
		var item domain.ResultsByHole
		if err := rows.Scan(
			&item.ID,
			&item.Par,
			&item.HoleNumber,
			&item.Shots,
			&item.RoundId,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListTournamentResults — JOIN пяти таблиц: турнир, площадка, участие, игрок, раунд.
// ID турнира передаётся через плейсхолдер ?, а не вставляется в строку запроса.
func (r *Repository) ListTournamentResults(ctx context.Context, tournamentID int64) ([]domain.TournamentResult, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.title,
		       COALESCE(v.name, ''),
		       p.last_name || ' ' || p.first_name,
		       COALESCE(pa.category, ''),
		       COALESCE(pa.handicap, 0),
		       ro.round_number,
		       COALESCE(ro.total_score, 0),
		       COALESCE(ro.score_to_par, 0)
		FROM tournaments t
		LEFT JOIN venues v ON v.id = t.venue_id
		JOIN participations pa ON pa.tournament_id = t.id
		JOIN players p ON p.id = pa.player_id
		JOIN rounds ro ON ro.participation_id = pa.id
		WHERE t.id = ?
		ORDER BY ro.round_number, ro.score_to_par, p.last_name
	`, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.TournamentResult, 0)
	for rows.Next() {
		var item domain.TournamentResult
		if err := rows.Scan(
			&item.Tournament,
			&item.Venue,
			&item.Player,
			&item.Category,
			&item.Handicap,
			&item.RoundNumber,
			&item.TotalScore,
			&item.ScoreToPar,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListTournamentDetails — JOIN: турниры, площадки, страны.
func (r *Repository) ListTournamentDetails(ctx context.Context) ([]domain.TournamentDetail, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.title, t.type, t.status,
		       COALESCE(t.start_date, ''), COALESCE(t.end_date, ''),
		       v.name, COALESCE(v.city, ''), c.name_country
		FROM tournaments t
		JOIN venues v ON v.id = t.venue_id
		JOIN countries c ON c.id = v.country_id
		ORDER BY t.start_date
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.TournamentDetail, 0)
	for rows.Next() {
		var item domain.TournamentDetail
		if err := rows.Scan(&item.ID, &item.Title, &item.Type, &item.Status, &item.StartDate, &item.EndDate,
			&item.Venue, &item.City, &item.Country); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListNewsWithTournament — JOIN: новости и турниры (LEFT JOIN: новость без турнира тоже попадёт в список).
func (r *Repository) ListNewsWithTournament(ctx context.Context) ([]domain.NewsWithTournament, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT n.id, n.title, COALESCE(n.published_at, ''), COALESCE(t.title, '')
		FROM news n
		LEFT JOIN tournaments t ON t.id = n.tournament_id
		ORDER BY n.published_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.NewsWithTournament, 0)
	for rows.Next() {
		var item domain.NewsWithTournament
		if err := rows.Scan(&item.ID, &item.Title, &item.PublishedAt, &item.Tournament); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListTournamentPlayers — JOIN: участия и игроки выбранного турнира.
func (r *Repository) ListTournamentPlayers(ctx context.Context, tournamentID int64) ([]domain.TournamentPlayer, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.last_name || ' ' || p.first_name,
		       COALESCE(pa.category, ''),
		       COALESCE(pa.handicap, 0)
		FROM participations pa
		JOIN players p ON p.id = pa.player_id
		WHERE pa.tournament_id = ?
		ORDER BY pa.handicap
	`, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.TournamentPlayer, 0)
	for rows.Next() {
		var item domain.TournamentPlayer
		if err := rows.Scan(&item.Player, &item.Category, &item.Handicap); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListPlayerHoles — JOIN пяти таблиц: результаты по лункам выбранного игрока.
func (r *Repository) ListPlayerHoles(ctx context.Context, playerID int64) ([]domain.PlayerHole, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.title, ro.round_number, h.hole_number, h.par, h.shots, h.shots - h.par
		FROM results_by_hole h
		JOIN rounds ro ON ro.id = h.round_id
		JOIN participations pa ON pa.id = ro.participation_id
		JOIN players p ON p.id = pa.player_id
		JOIN tournaments t ON t.id = pa.tournament_id
		WHERE p.id = ?
		ORDER BY t.start_date, ro.round_number, h.hole_number
	`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.PlayerHole, 0)
	for rows.Next() {
		var item domain.PlayerHole
		if err := rows.Scan(&item.Tournament, &item.RoundNumber, &item.HoleNumber,
			&item.Par, &item.Shots, &item.ToPar); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListPlayerStats — JOIN + GROUP BY: сводка по каждому игроку (LEFT JOIN: игрок без раундов остаётся в списке).
func (r *Repository) ListPlayerStats(ctx context.Context) ([]domain.PlayerStats, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.last_name || ' ' || p.first_name,
		       COUNT(DISTINCT pa.tournament_id),
		       COUNT(ro.id),
		       COALESCE(ROUND(AVG(ro.total_score), 1), 0),
		       COALESCE(MIN(ro.total_score), 0)
		FROM players p
		LEFT JOIN participations pa ON pa.player_id = p.id
		LEFT JOIN rounds ro ON ro.participation_id = pa.id
		GROUP BY p.id
		ORDER BY AVG(ro.total_score)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.PlayerStats, 0)
	for rows.Next() {
		var item domain.PlayerStats
		if err := rows.Scan(&item.ID, &item.Player, &item.Tournaments, &item.Rounds,
			&item.AvgScore, &item.BestScore); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
