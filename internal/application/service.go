package application

import (
	"context"

	"example.com/go-sqlite-template/internal/domain"
)

// Repository — контракт с хранилищем.
// Сервис не должен знать, что данные находятся в SQLite.
type Repository interface {
	ListNews(ctx context.Context) ([]domain.News, error)
	ListTournaments(ctx context.Context) ([]domain.Tournaments, error)
	ListPlayers(ctx context.Context) ([]domain.Players, error)
	ListVenues(ctx context.Context) ([]domain.Venues, error)
	ListCountries(ctx context.Context) ([]domain.Countries, error)
	ListParticipations(ctx context.Context) ([]domain.Participations, error)
	ListRounds(ctx context.Context) ([]domain.Rounds, error)
	ListResultsByHole(ctx context.Context) ([]domain.ResultsByHole, error)
	ListTournamentResults(ctx context.Context, tournamentID int64) ([]domain.TournamentResult, error)
	ListTournamentDetails(ctx context.Context) ([]domain.TournamentDetail, error)
	ListNewsWithTournament(ctx context.Context) ([]domain.NewsWithTournament, error)
	ListTournamentPlayers(ctx context.Context, tournamentID int64) ([]domain.TournamentPlayer, error)
	ListPlayerHoles(ctx context.Context, playerID int64) ([]domain.PlayerHole, error)
	ListPlayerStats(ctx context.Context) ([]domain.PlayerStats, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListNews(ctx context.Context) ([]domain.News, error) {
	return s.repo.ListNews(ctx)
}

func (s *Service) ListTournaments(ctx context.Context) ([]domain.Tournaments, error) {
	return s.repo.ListTournaments(ctx)
}

func (s *Service) ListPlayers(ctx context.Context) ([]domain.Players, error) {
	return s.repo.ListPlayers(ctx)
}

func (s *Service) ListVenues(ctx context.Context) ([]domain.Venues, error) {
	return s.repo.ListVenues(ctx)
}

func (s *Service) ListCountries(ctx context.Context) ([]domain.Countries, error) {
	return s.repo.ListCountries(ctx)
}

func (s *Service) ListParticipations(ctx context.Context) ([]domain.Participations, error) {
	return s.repo.ListParticipations(ctx)
}

func (s *Service) ListRounds(ctx context.Context) ([]domain.Rounds, error) {
	return s.repo.ListRounds(ctx)
}

func (s *Service) ListResultsByHole(ctx context.Context) ([]domain.ResultsByHole, error) {
	return s.repo.ListResultsByHole(ctx)
}

// ListTournamentResults — итоги турнира: лучший результат в начале списка.
func (s *Service) ListTournamentResults(ctx context.Context, tournamentID int64) ([]domain.TournamentResult, error) {
	return s.repo.ListTournamentResults(ctx, tournamentID)
}

func (s *Service) ListTournamentDetails(ctx context.Context) ([]domain.TournamentDetail, error) {
	return s.repo.ListTournamentDetails(ctx)
}

func (s *Service) ListNewsWithTournament(ctx context.Context) ([]domain.NewsWithTournament, error) {
	return s.repo.ListNewsWithTournament(ctx)
}

func (s *Service) ListTournamentPlayers(ctx context.Context, tournamentID int64) ([]domain.TournamentPlayer, error) {
	return s.repo.ListTournamentPlayers(ctx, tournamentID)
}

func (s *Service) ListPlayerHoles(ctx context.Context, playerID int64) ([]domain.PlayerHole, error) {
	return s.repo.ListPlayerHoles(ctx, playerID)
}

func (s *Service) ListPlayerStats(ctx context.Context) ([]domain.PlayerStats, error) {
	return s.repo.ListPlayerStats(ctx)
}
