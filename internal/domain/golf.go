package domain

type News struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Summary      string `json:"summary"`
	PublishedAt  string `json:"published_at"`
	TournamentId int64  `json:"tournament_id"`
	SourceUrl    string `json:"source_url"`
}

type Tournaments struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	VenueId   int64  `json:"venue_id"`
}

type Players struct {
	ID         int64  `json:"id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	MiddleName string `json:"middle_name"`
	BirthDate  string `json:"birth_date"`
}

type Venues struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CountryId int64  `json:"country_id"`
	City      string `json:"city"`
	Address   string `json:"address"`
	Website   string `json:"website"`
}

type Countries struct {
	ID          int64  `json:"id"`
	NameCountry string `json:"name_country"`
	CountryCode string `json:"country_code"`
}

type Participations struct {
	ID           int64   `json:"id"`
	TournamentId int64   `json:"tournament_id"`
	PlayerId     int64   `json:"player_id"`
	Category     string  `json:"category"`
	Handicap     float32 `json:"handicap"`
}

type Rounds struct {
	ID              int64 `json:"id"`
	ParticipationId int64 `json:"participation_id"`
	RoundNumber     int64 `json:"round_number"`
	TotalScore      int64 `json:"total_score"`
	ScoreToPar      int64 `json:"score_to_par"`
}

type ResultsByHole struct {
	ID         int64 `json:"id"`
	Par        int64 `json:"par"`
	HoleNumber int64 `json:"hole_number"`
	Shots      int64 `json:"shots"`
	RoundId    int64 `json:"round_id"`
}

// TournamentResult — результат игрока в турнире (объединение нескольких таблиц).
type TournamentResult struct {
	Tournament  string  `json:"tournament"`
	Venue       string  `json:"venue"`
	Player      string  `json:"player"`
	Category    string  `json:"category"`
	Handicap    float32 `json:"handicap"`
	RoundNumber int64   `json:"round_number"`
	TotalScore  int64   `json:"total_score"`
	ScoreToPar  int64   `json:"score_to_par"`
}

// TournamentDetail — турнир вместе с площадкой и страной (JOIN: tournaments, venues, countries).
type TournamentDetail struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Venue     string `json:"venue"`
	City      string `json:"city"`
	Country   string `json:"country"`
}

// NewsWithTournament — новость с названием турнира (JOIN: news, tournaments).
type NewsWithTournament struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	PublishedAt string `json:"published_at"`
	Tournament  string `json:"tournament"`
}

// TournamentPlayer — участник турнира (JOIN: participations, players).
type TournamentPlayer struct {
	Player   string  `json:"player"`
	Category string  `json:"category"`
	Handicap float32 `json:"handicap"`
}

// PlayerHole — результат игрока на лунке (JOIN: results_by_hole, rounds, participations, players, tournaments).
type PlayerHole struct {
	Tournament  string `json:"tournament"`
	RoundNumber int64  `json:"round_number"`
	HoleNumber  int64  `json:"hole_number"`
	Par         int64  `json:"par"`
	Shots       int64  `json:"shots"`
	ToPar       int64  `json:"to_par"`
}

// PlayerStats — сводка по игроку (JOIN + GROUP BY: players, participations, rounds).
type PlayerStats struct {
	ID          int64   `json:"id"`
	Player      string  `json:"player"`
	Tournaments int64   `json:"tournaments"`
	Rounds      int64   `json:"rounds"`
	AvgScore    float64 `json:"avg_score"`
	BestScore   int64   `json:"best_score"`
}
