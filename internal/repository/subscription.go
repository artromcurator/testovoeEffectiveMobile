package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/forIinRanger/subscriptions-service/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("подписка не найдена")

type SubscriptionRepository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, s *model.Subscription) (*model.Subscription, error) {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`

	row := r.db.QueryRow(ctx, query,
		s.ID, s.ServiceName, s.Price, s.UserID,
		s.StartDate, s.EndDate, s.CreatedAt, s.UpdatedAt,
	)

	return scanSubscription(row)
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1`

	row := r.db.QueryRow(ctx, query, id)
	sub, err := scanSubscription(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return sub, err
}

func (r *SubscriptionRepository) List(ctx context.Context, userID *uuid.UUID, serviceName *string) ([]*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE ($1::uuid IS NULL OR user_id = $1)
		  AND ($2::text IS NULL OR service_name ILIKE $2)
		ORDER BY created_at DESC`

	var userIDParam interface{}
	if userID != nil {
		userIDParam = *userID
	}

	var serviceNameParam interface{}
	if serviceName != nil {
		serviceNameParam = "%" + *serviceName + "%"
	}

	rows, err := r.db.Query(ctx, query, userIDParam, serviceNameParam)
	if err != nil {
		return nil, fmt.Errorf("запрос на вывод подписок: %w", err)
	}
	defer rows.Close()

	var subs []*model.Subscription
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, rows.Err()
}

func (r *SubscriptionRepository) Update(ctx context.Context, id uuid.UUID, req *model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.ServiceName != nil {
		existing.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		existing.Price = *req.Price
	}
	if req.StartDate != nil {
		t, err := parseMonthYear(*req.StartDate)
		if err != nil {
			return nil, err
		}
		existing.StartDate = t
	}
	if req.EndDate != nil {
		t, err := parseMonthYear(*req.EndDate)
		if err != nil {
			return nil, err
		}
		existing.EndDate = &t
	}
	existing.UpdatedAt = time.Now().UTC()

	query := `
		UPDATE subscriptions
		SET service_name=$2, price=$3, start_date=$4, end_date=$5, updated_at=$6
		WHERE id=$1
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`

	row := r.db.QueryRow(ctx, query,
		existing.ID, existing.ServiceName, existing.Price,
		existing.StartDate, existing.EndDate, existing.UpdatedAt,
	)
	return scanSubscription(row)
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}
	if res.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SubscriptionRepository) TotalCost(ctx context.Context, from, to time.Time, userID *uuid.UUID, serviceName *string) (int, error) {
	query := `
		SELECT COALESCE(SUM(
			price * (
				-- number of months the subscription overlaps with [from, to]
				EXTRACT(YEAR FROM AGE(
					LEAST(COALESCE(end_date, $2), $2),
					GREATEST(start_date, $1)
				)) * 12 +
				EXTRACT(MONTH FROM AGE(
					LEAST(COALESCE(end_date, $2), $2),
					GREATEST(start_date, $1)
				)) + 1
			)
		), 0)::int
		FROM subscriptions
		WHERE
			start_date <= $2
			AND (end_date IS NULL OR end_date >= $1)
			AND ($3::uuid IS NULL OR user_id = $3)
			AND ($4::text IS NULL OR service_name ILIKE $4)`

	var userIDParam interface{}
	if userID != nil {
		userIDParam = *userID
	}
	var serviceNameParam interface{}
	if serviceName != nil {
		serviceNameParam = "%" + *serviceName + "%"
	}

	var total int
	err := r.db.QueryRow(ctx, query, from, to, userIDParam, serviceNameParam).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("total cost query: %w", err)
	}
	return total, nil
}

type scannable interface {
	Scan(dest ...any) error
}

func scanSubscription(row scannable) (*model.Subscription, error) {
	var s model.Subscription
	err := row.Scan(
		&s.ID, &s.ServiceName, &s.Price, &s.UserID,
		&s.StartDate, &s.EndDate, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func parseMonthYear(s string) (time.Time, error) {
	t, err := time.Parse("01-2006", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date format %q, expected MM-YYYY", s)
	}
	return t, nil
}
