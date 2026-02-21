package service

import (
	"context"
	"subscription-service/internal/domain"
	"subscription-service/internal/repository"
	"subscription-service/pkg/errors"
)

type Service interface {
	Create(ctx context.Context, sub domain.Subscription) (string, error)
	GetByID(ctx context.Context, id string) (*domain.Subscription, error)
	GetList(ctx context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error)
	Update(ctx context.Context, id string, sub domain.Subscription) error
	Delete(ctx context.Context, id string) error
	GetTotalCost(ctx context.Context, filter domain.CostFilter) (int, error)
}

type Impl struct {
	repo repository.PostgresRepo
}

func NewService(repo *repository.PostgresRepo) *Impl {
	return &Impl{repo: *repo}
}

func (s *Impl) Create(ctx context.Context, sub domain.Subscription) (string, error) {
	// Проверяем даты
	if sub.EndDate != nil {
		start, err := domain.ParseMonthDate(sub.StartDate)
		if err != nil {
			return "", errors.NewBadRequest("неверный формат start_date", err)
		}
		end, err := domain.ParseMonthDate(*sub.EndDate)
		if err != nil {
			return "", errors.NewBadRequest("неверный формат end_date", err)
		}
		if end.Before(start) {
			return "", errors.NewBadRequest("end_date не может быть раньше start_date", nil)
		}
	}

	id, err := s.repo.Create(ctx, sub)
	if err != nil {
		return "", errors.NewInternal("не удалось создать подписку", err)
	}
	return id, nil
}

func (s *Impl) GetByID(ctx context.Context, id string) (*domain.Subscription, error) {
	sub, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.NewInternal("ошибка базы данных", err)
	}
	if sub == nil {
		return nil, errors.NewNotFound("подписка не найдена")
	}
	return sub, nil
}

func (s *Impl) GetList(ctx context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error) {
	subs, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, errors.NewInternal("не удалось получить список подписок", err)
	}
	return subs, nil
}

func (s *Impl) Update(ctx context.Context, id string, sub domain.Subscription) error {
	if err := s.repo.Update(ctx, id, sub); err != nil {
		return errors.NewInternal("не удалось обновить подписку", err)
	}
	return nil
}

func (s *Impl) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return errors.NewInternal("не удалось удалить подписку", err)
	}
	return nil
}

func (s *Impl) GetTotalCost(ctx context.Context, filter domain.CostFilter) (int, error) {
	start, err := domain.ParseMonthDate(filter.StartDate)
	if err != nil {
		return 0, errors.NewBadRequest("неверный формат start_date", err)
	}
	end, err := domain.ParseMonthDate(filter.EndDate)
	if err != nil {
		return 0, errors.NewBadRequest("неверный формат end_date", err)
	}

	if end.Before(start) {
		return 0, errors.NewBadRequest("end_date не может быть раньше start_date", nil)
	}

	total, err := s.repo.CalculateCost(ctx, filter)
	if err != nil {
		return 0, errors.NewInternal("не удалось подсчитать стоимость", err)
	}

	return total, nil
}
