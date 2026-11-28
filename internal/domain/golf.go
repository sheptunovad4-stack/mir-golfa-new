package domain

type News struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Summary      string `json:"summary"`
	PublishedAt  string `json:"published_at"`
	TournamentId int64  `json:"tournament_id"`
	SourceUrl    string `json:"source_url_address"`
}

// TODO: добавьте структуры для таблиц своей предметной области.
