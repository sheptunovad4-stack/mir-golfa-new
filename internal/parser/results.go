package parser

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// ResultsFile — согласованная выгрузка индивидуальных результатов.
// Даты рождения, контакты и другие лишние персональные сведения не импортируются.
type ResultsFile struct {
	Source       string         `json:"source"`
	TournamentID int64          `json:"tournament_id"` // локальный ID из /api/tournaments
	Players      []PlayerResult `json:"players"`
}
type PlayerResult struct {
	ExternalID string   `json:"external_id"`
	FirstName  string   `json:"first_name"`
	LastName   string   `json:"last_name"`
	Category   string   `json:"category"`
	Handicap   *float64 `json:"handicap"`
	Rounds     []Round  `json:"rounds"`
}
type Round struct {
	Number     int    `json:"round_number"`
	TotalScore *int   `json:"total_score"`
	ScoreToPar *int   `json:"score_to_par"`
	Holes      []Hole `json:"holes"`
}
type Hole struct {
	Number int `json:"hole_number"`
	Par    int `json:"par"`
	Shots  int `json:"shots"`
}

func ReadResults(r io.Reader) (ResultsFile, error) {
	var f ResultsFile
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	if err := d.Decode(&f); err != nil {
		return f, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return f, fmt.Errorf("ожидается один JSON-объект")
	}
	if strings.TrimSpace(f.Source) == "" || f.TournamentID <= 0 || len(f.Players) == 0 {
		return f, fmt.Errorf("source, tournament_id и players обязательны")
	}
	seen := map[string]bool{}
	for _, p := range f.Players {
		if strings.TrimSpace(p.ExternalID) == "" || strings.TrimSpace(p.FirstName) == "" || strings.TrimSpace(p.LastName) == "" || seen[p.ExternalID] {
			return f, fmt.Errorf("неверный или повторный игрок %q", p.ExternalID)
		}
		seen[p.ExternalID] = true
		rounds := map[int]bool{}
		for _, round := range p.Rounds {
			if round.Number < 1 || round.Number > 10 || rounds[round.Number] || (round.TotalScore != nil && *round.TotalScore <= 0) {
				return f, fmt.Errorf("неверный раунд игрока %s", p.ExternalID)
			}
			rounds[round.Number] = true
			holes := map[int]bool{}
			for _, h := range round.Holes {
				if h.Number < 1 || h.Number > 18 || h.Par < 3 || h.Par > 6 || h.Shots <= 0 || holes[h.Number] {
					return f, fmt.Errorf("неверная лунка игрока %s", p.ExternalID)
				}
				holes[h.Number] = true
			}
		}
	}
	return f, nil
}
