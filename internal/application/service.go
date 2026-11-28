package application

import (
	"context"

	"example.com/go-sqlite-template/internal/domain"
)

// Repository — контракт с хранилищем.
// Сервис не должен знать, что данные находятся в SQLite.
type Repository interface {
	ListExamples(ctx context.Context) ([]domain.Example, error)

	// TODO: методы получения данных из ваших таблиц.
	// Например: ListPlayers(ctx context.Context) ([]domain.Player, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListExamples(ctx context.Context) ([]domain.Example, error) {
	return s.repo.ListExamples(ctx)
}

// TODO: добавьте методы сервиса для своей предметной области.
// Здесь будут проверки и бизнес-правила; SQL сюда писать не нужно.
