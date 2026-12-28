package main

import (
	"context"
	"errors"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/postgres"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/users/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type db struct {
	pool *pgxpool.Pool
}

func (d db) queries() *sqlc.Queries {
	return sqlc.New(d.pool)
}

func (d db) GetUser(ctx context.Context, userID string) (sqlc.User, error) {
	user, err := d.queries().GetUser(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.User{
			Balance: 0,
		}, nil
	}

	return user, err
}

func (d db) UpdateBalance(ctx context.Context, userID string, amountChange int) error {
	return postgres.RunInTransaction(ctx, d.pool, func(tx pgx.Tx) error {
		queries := sqlc.New(tx)

		user, err := queries.GetUserForUpdate(ctx, userID)
		if err != nil {
			return err
		}

		balance := int(user.Balance) + amountChange
		if balance < 0 {
			return errors.New("balance cannot be smaller than 0")
		}

		return queries.UpdateBalance(ctx, sqlc.UpdateBalanceParams{
			ID:      userID,
			Balance: int32(balance),
		})
	})
}

func (d db) UpdateLastIP(ctx context.Context, userID string, lastIP string) error {
	return d.queries().UpdateLastIP(ctx, sqlc.UpdateLastIPParams{
		ID:     userID,
		LastIp: lastIP,
	})
}
