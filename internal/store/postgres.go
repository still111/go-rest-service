package store

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-rest-service/internal/model"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, databaseURL string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		slog.ErrorContext(ctx, "postgres_connect", "phase", "pool_new", "err", err)
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		slog.ErrorContext(ctx, "postgres_connect", "phase", "ping", "err", err)
		pool.Close()
		return nil, err
	}
	slog.InfoContext(ctx, "postgres_connect", "phase", "ok")
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() {
	p.pool.Close()
}

func endNullableColumns(sub model.Subscription) (any, any) {
	if sub.End == nil {
		return nil, nil
	}
	return sub.End.Year, sub.End.Month
}

func (p *Postgres) Create(ctx context.Context, sub model.Subscription) error {
	endY, endM := endNullableColumns(sub)
	_, err := p.pool.Exec(ctx, `
INSERT INTO subscriptions (id, service_name, monthly_price_rubles, user_id, start_year, start_month, end_year, end_month)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
`, sub.ID, sub.ServiceName, sub.MonthlyPriceRubles, sub.UserID,
		sub.Start.Year, sub.Start.Month, endY, endM)
	return err
}

func (p *Postgres) Get(ctx context.Context, id uuid.UUID) (model.Subscription, bool, error) {
	row := p.pool.QueryRow(ctx, `
SELECT id, service_name, monthly_price_rubles, user_id, start_year, start_month, end_year, end_month
FROM subscriptions WHERE id = $1
`, id)
	sub, err := scanSubscription(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Subscription{}, false, nil
		}
		return model.Subscription{}, false, err
	}
	return sub, true, nil
}

func (p *Postgres) Replace(ctx context.Context, sub model.Subscription) (bool, error) {
	endY, endM := endNullableColumns(sub)
	tag, err := p.pool.Exec(ctx, `
UPDATE subscriptions SET
	service_name = $2,
	monthly_price_rubles = $3,
	user_id = $4,
	start_year = $5,
	start_month = $6,
	end_year = $7,
	end_month = $8
WHERE id = $1
`, sub.ID, sub.ServiceName, sub.MonthlyPriceRubles, sub.UserID,
		sub.Start.Year, sub.Start.Month, endY, endM)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (p *Postgres) Delete(ctx context.Context, id uuid.UUID) (bool, error) {
	tag, err := p.pool.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (p *Postgres) List(ctx context.Context, userID *uuid.UUID) ([]model.Subscription, error) {
	var (
		rows pgx.Rows
		err  error
	)
	if userID != nil {
		rows, err = p.pool.Query(ctx, `
SELECT id, service_name, monthly_price_rubles, user_id, start_year, start_month, end_year, end_month
FROM subscriptions WHERE user_id = $1 ORDER BY created_at ASC`, *userID)
	} else {
		rows, err = p.pool.Query(ctx, `
SELECT id, service_name, monthly_price_rubles, user_id, start_year, start_month, end_year, end_month
FROM subscriptions ORDER BY created_at ASC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Subscription
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSubscription(row rowScanner) (model.Subscription, error) {
	var sub model.Subscription
	var endY, endM sql.NullInt32
	err := row.Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.MonthlyPriceRubles,
		&sub.UserID,
		&sub.Start.Year,
		&sub.Start.Month,
		&endY,
		&endM,
	)
	if err != nil {
		return model.Subscription{}, err
	}
	if endY.Valid && endM.Valid {
		sub.End = &model.YearMonth{Year: int(endY.Int32), Month: int(endM.Int32)}
	}
	return sub, nil
}
