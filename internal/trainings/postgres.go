package main

import (
	"context"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/auth"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/postgres"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainings/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type db struct {
	pool *pgxpool.Pool
}

func (d db) RunTransaction(ctx context.Context, f func(queries *sqlc.Queries) error) error {
	return postgres.RunInTransaction(ctx, d.pool, func(tx pgx.Tx) error {
		return f(sqlc.New(tx))
	})
}

func (d db) GetTrainings(ctx context.Context, user auth.User) ([]Training, error) {
	queries := sqlc.New(d.pool)
	timeFrom := time.Now().Add(-time.Hour * 24)

	var rows []sqlc.Training
	var err error

	if user.Role == "trainer" {
		rows, err = queries.GetTrainings(ctx, timeFrom)
	} else {
		rows, err = queries.GetTrainingsOfUser(ctx, sqlc.GetTrainingsOfUserParams{
			Time:     timeFrom,
			UserUuid: user.UUID,
		})
	}
	if err != nil {
		return nil, err
	}

	var trainings []Training

	for _, row := range rows {
		t := trainingFromRow(row)

		t.CanBeCancelled = t.canBeCancelled()
		t.MoveRequiresAccept = !t.canBeCancelled()

		trainings = append(trainings, t)
	}

	return trainings, nil
}

func getTraining(ctx context.Context, queries *sqlc.Queries, trainingUUID string) (Training, error) {
	row, err := queries.GetTraining(ctx, trainingUUID)
	if err != nil {
		return Training{}, err
	}

	return trainingFromRow(row), nil
}

func updateTraining(ctx context.Context, queries *sqlc.Queries, training Training) error {
	return queries.UpdateTraining(ctx, sqlc.UpdateTrainingParams{
		Uuid:           training.Uuid,
		Time:           training.Time,
		Notes:          training.Notes,
		ProposedTime:   training.ProposedTime,
		MoveProposedBy: training.MoveProposedBy,
	})
}

func trainingFromRow(row sqlc.Training) Training {
	return Training{
		Uuid:           row.Uuid,
		UserUuid:       row.UserUuid,
		User:           row.UserName,
		Time:           row.Time,
		Notes:          row.Notes,
		ProposedTime:   row.ProposedTime,
		MoveProposedBy: row.MoveProposedBy,
	}
}
