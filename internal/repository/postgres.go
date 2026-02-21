package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
	"subscription-service/internal/domain"
)

type PostgresRepo struct {
	db     *sqlx.DB
	logger *zap.Logger
}

func NewPostgresRepo(db *sqlx.DB, logger *zap.Logger) *PostgresRepo {
	return &PostgresRepo{db: db, logger: logger}
}

// Create — создаёт новую подписку
func (r *PostgresRepo) Create(ctx context.Context, sub domain.Subscription) (string, error) {
	id := uuid.New().String()

	startTime, err := domain.ParseMonthDate(sub.StartDate)
	if err != nil {
		return "", err
	}

	var endTime sql.NullTime
	if sub.EndDate != nil {
		parsedEnd, err := domain.ParseMonthDate(*sub.EndDate)
		if err != nil {
			return "", err
		}
		endTime = sql.NullTime{Time: parsedEnd, Valid: true}
	}

	query := `INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err = r.db.ExecContext(ctx, query, id, sub.ServiceName, sub.Price, sub.UserID, startTime, endTime)
	if err != nil {
		r.logger.Error("не удалось создать подписку", zap.Error(err))
		return "", err
	}

	return id, nil
}

// GetByID — получить подписку по ID
func (r *PostgresRepo) GetByID(ctx context.Context, id string) (*domain.Subscription, error) {
	var sub domain.Subscription
	query := `SELECT id, service_name, price, user_id, to_char(start_date, 'MM-YYYY') as start_date,
              CASE WHEN end_date IS NOT NULL THEN to_char(end_date, 'MM-YYYY') ELSE NULL END as end_date
              FROM subscriptions WHERE id = $1`

	err := r.db.GetContext(ctx, &sub, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		r.logger.Error("не удалось получить подписку по ID", zap.Error(err))
		return nil, err
	}
	return &sub, nil
}

// List — получить список подписок с фильтрацией
func (r *PostgresRepo) List(ctx context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, to_char(start_date, 'MM-YYYY') as start_date,
              CASE WHEN end_date IS NOT NULL THEN to_char(end_date, 'MM-YYYY') ELSE NULL END as end_date
              FROM subscriptions WHERE TRUE`

	args := []interface{}{}
	argNum := 1

	if filter.UserID != "" {
		query += fmt.Sprintf(" AND user_id=$%d", argNum)
		args = append(args, filter.UserID)
		argNum++
	}

	if filter.ServiceName != "" {
		query += fmt.Sprintf(" AND service_name=$%d", argNum)
		args = append(args, filter.ServiceName)
		argNum++
	}

	var subs []domain.Subscription
	err := r.db.SelectContext(ctx, &subs, query, args...)
	if err != nil {
		r.logger.Error("не удалось получить список подписок", zap.Error(err))
		return nil, err
	}
	return subs, nil
}

// Update — обновить подписку
func (r *PostgresRepo) Update(ctx context.Context, id string, sub domain.Subscription) error {
	startTime, err := domain.ParseMonthDate(sub.StartDate)
	if err != nil {
		return err
	}

	var endTime sql.NullTime
	if sub.EndDate != nil {
		parsedEnd, err := domain.ParseMonthDate(*sub.EndDate)
		if err != nil {
			return err
		}
		endTime = sql.NullTime{Time: parsedEnd, Valid: true}
	}

	query := `UPDATE subscriptions SET service_name=$1, price=$2, user_id=$3, start_date=$4, end_date=$5 WHERE id=$6`
	_, err = r.db.ExecContext(ctx, query, sub.ServiceName, sub.Price, sub.UserID, startTime, endTime, id)
	if err != nil {
		r.logger.Error("не удалось обновить подписку", zap.Error(err))
	}
	return err
}

// Delete — удалить подписку
func (r *PostgresRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM subscriptions WHERE id = $1", id)
	if err != nil {
		r.logger.Error("не удалось удалить подписку", zap.Error(err))
	}
	return err
}

// CalculateCost — подсчитать общую стоимость подписки за период
func (r *PostgresRepo) CalculateCost(ctx context.Context, filter domain.CostFilter) (int, error) {
	pStart, err := domain.ParseMonthDate(filter.StartDate)
	if err != nil {
		return 0, err
	}
	pEnd, err := domain.ParseMonthDate(filter.EndDate)
	if err != nil {
		return 0, err
	}

	endOfMonth := pEnd.AddDate(0, 1, -1)

	query := `SELECT COALESCE(SUM(price), 0) FROM subscriptions
              WHERE user_id = $1 AND service_name = $2
              AND start_date <= $3
              AND (end_date IS NULL OR end_date >= $4)`

	var total int
	err = r.db.GetContext(ctx, &total, query, filter.UserID, filter.ServiceName, endOfMonth, pStart)
	if err != nil {
		r.logger.Error("не удалось подсчитать стоимость", zap.Error(err))
		return 0, err
	}
	return total, nil
}
