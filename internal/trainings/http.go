package main

import (
	"context"
	"net/http"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/auth"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/genproto/trainer"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/genproto/users"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/server/httperr"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainings/sqlc"
	"github.com/go-chi/chi"
	"github.com/go-chi/render"
	"github.com/golang/protobuf/ptypes"
	"github.com/google/uuid"
	"github.com/pkg/errors"
)

type HttpServer struct {
	db            db
	trainerClient trainer.TrainerServiceClient
	usersClient   users.UsersServiceClient
}

func (h HttpServer) GetTrainings(w http.ResponseWriter, r *http.Request) {
	user, err := auth.UserFromCtx(r.Context())
	if err != nil {
		httperr.Unauthorised("no-user-found", err, w, r)
		return
	}

	trainings, err := h.db.GetTrainings(r.Context(), user)
	if err != nil {
		httperr.InternalError("cannot-get-trainings", err, w, r)
		return
	}

	trainingsResp := Trainings{trainings}

	render.Respond(w, r, trainingsResp)
}

func (h HttpServer) CreateTraining(w http.ResponseWriter, r *http.Request) {
	postTraining := PostTraining{}
	if err := render.Decode(r, &postTraining); err != nil {
		httperr.BadRequest("invalid-request", err, w, r)
		return
	}

	// sanity check
	if len(postTraining.Notes) > 1000 {
		httperr.BadRequest("note-too-big", nil, w, r)
		return
	}

	user, err := auth.UserFromCtx(r.Context())
	if err != nil {
		httperr.Unauthorised("no-user-found", err, w, r)
		return
	}
	if user.Role != "attendee" {
		httperr.Unauthorised("invalid-role", nil, w, r)
		return
	}

	training := &Training{
		Notes:    postTraining.Notes,
		Time:     postTraining.Time,
		User:     user.DisplayName,
		UserUuid: user.UUID,
		Uuid:     uuid.New().String(),
	}

	err = h.db.RunTransaction(r.Context(), func(queries *sqlc.Queries) error {
		ctx := r.Context()

		trainingsCount, err := queries.CountTrainingsAt(ctx, postTraining.Time)
		if err != nil {
			return errors.Wrap(err, "unable to get actual trainings")
		}
		if trainingsCount > 0 {
			return errors.Errorf("there is training already at %s", postTraining.Time)
		}

		_, err = h.usersClient.UpdateTrainingBalance(ctx, &users.UpdateTrainingBalanceRequest{
			UserId:       user.UUID,
			AmountChange: -1,
		})
		if err != nil {
			return errors.Wrap(err, "unable to change trainings balance")
		}

		timestamp, err := ptypes.TimestampProto(postTraining.Time)
		if err != nil {
			return errors.Wrap(err, "unable to convert time to proto timestamp")
		}
		_, err = h.trainerClient.UpdateHour(ctx, &trainer.UpdateHourRequest{
			Time:                 timestamp,
			HasTrainingScheduled: true,
			Available:            false,
		})
		if err != nil {
			return errors.Wrap(err, "unable to update trainer hour")
		}

		return queries.CreateTraining(ctx, sqlc.CreateTrainingParams{
			Uuid:     training.Uuid,
			UserUuid: training.UserUuid,
			UserName: training.User,
			Time:     training.Time,
			Notes:    training.Notes,
		})
	})
	if err != nil {
		httperr.InternalError("cannot-create-training", err, w, r)
		return
	}
}

func (h HttpServer) CancelTraining(w http.ResponseWriter, r *http.Request) {
	trainingUUID := r.Context().Value("trainingUUID").(string)

	user, err := auth.UserFromCtx(r.Context())
	if err != nil {
		httperr.Unauthorised("no-user-found", err, w, r)
		return
	}

	err = h.db.RunTransaction(r.Context(), func(queries *sqlc.Queries) error {
		ctx := r.Context()

		training, err := getTraining(ctx, queries, trainingUUID)
		if err != nil {
			return errors.Wrap(err, "could not find training")
		}

		if user.Role != "trainer" && training.UserUuid != user.UUID {
			return errors.Errorf("user '%s' is trying to cancel training of user '%s'", user.UUID, training.UserUuid)
		}

		var trainingBalanceDelta int64
		if training.canBeCancelled() {
			// just give training back
			trainingBalanceDelta = 1
		} else {
			if user.Role == "trainer" {
				// 1 for cancelled training +1 fine for cancelling by trainer less than 24h before training
				trainingBalanceDelta = 2
			} else {
				// fine for cancelling less than 24h before training
				trainingBalanceDelta = 0
			}
		}

		if trainingBalanceDelta != 0 {
			_, err := h.usersClient.UpdateTrainingBalance(ctx, &users.UpdateTrainingBalanceRequest{
				UserId:       training.UserUuid,
				AmountChange: trainingBalanceDelta,
			})
			if err != nil {
				return errors.Wrap(err, "unable to change trainings balance")
			}
		}

		timestamp, err := ptypes.TimestampProto(training.Time)
		if err != nil {
			return errors.Wrap(err, "unable to convert time to proto timestamp")
		}
		_, err = h.trainerClient.UpdateHour(ctx, &trainer.UpdateHourRequest{
			Time:                 timestamp,
			HasTrainingScheduled: false,
			Available:            true,
		})
		if err != nil {
			return errors.Wrap(err, "unable to update trainer hour")
		}

		return queries.DeleteTraining(ctx, trainingUUID)
	})
	if err != nil {
		httperr.InternalError("cannot-update-training", err, w, r)
		return
	}
}

func (h HttpServer) RescheduleTraining(w http.ResponseWriter, r *http.Request) {
	trainingUUID := chi.URLParam(r, "trainingUUID")

	rescheduleTraining := PostTraining{}
	if err := render.Decode(r, &rescheduleTraining); err != nil {
		httperr.BadRequest("invalid-request", err, w, r)
		return
	}

	// sanity check
	if len(rescheduleTraining.Notes) > 1000 {
		httperr.BadRequest("note-too-big", nil, w, r)
		return
	}

	user, err := auth.UserFromCtx(r.Context())
	if err != nil {
		httperr.Unauthorised("no-user-found", err, w, r)
		return
	}

	err = h.db.RunTransaction(r.Context(), func(queries *sqlc.Queries) error {
		ctx := r.Context()

		training, err := getTraining(ctx, queries, trainingUUID)
		if err != nil {
			return errors.Wrap(err, "could not find training")
		}

		trainingsCount, err := queries.CountTrainingsAt(ctx, rescheduleTraining.Time)
		if err != nil {
			return errors.Wrap(err, "unable to get actual trainings")
		}
		if trainingsCount > 0 {
			return errors.Errorf("there is training already at %s", rescheduleTraining.Time)
		}

		if training.canBeCancelled() {
			err = h.rescheduleTraining(ctx, training.Time, rescheduleTraining.Time)
			if err != nil {
				return errors.Wrap(err, "unable to reschedule training")
			}

			training.Time = rescheduleTraining.Time
			training.Notes = rescheduleTraining.Notes
		} else {
			training.ProposedTime = &rescheduleTraining.Time
			training.MoveProposedBy = &user.Role
			training.Notes = rescheduleTraining.Notes
		}

		return updateTraining(ctx, queries, training)
	})
	if err != nil {
		httperr.InternalError("cannot-update-training", err, w, r)
		return
	}
}

func (h HttpServer) ApproveRescheduleTraining(w http.ResponseWriter, r *http.Request) {
	trainingUUID := chi.URLParam(r, "trainingUUID")

	user, err := auth.UserFromCtx(r.Context())
	if err != nil {
		httperr.Unauthorised("no-user-found", err, w, r)
		return
	}

	err = h.db.RunTransaction(r.Context(), func(queries *sqlc.Queries) error {
		ctx := r.Context()

		training, err := getTraining(ctx, queries, trainingUUID)
		if err != nil {
			return errors.Wrap(err, "could not find training")
		}

		if training.ProposedTime == nil {
			return errors.New("training has no proposed time")
		}
		if training.MoveProposedBy == nil {
			return errors.New("training has no MoveProposedBy")
		}
		if *training.MoveProposedBy == "trainer" && training.UserUuid != user.UUID {
			return errors.Errorf("user '%s' cannot approve reschedule of user '%s'", user.UUID, training.UserUuid)
		}
		if *training.MoveProposedBy == user.Role {
			return errors.New("reschedule cannot be accepted by requesting person")
		}

		training.Time = *training.ProposedTime
		training.ProposedTime = nil

		return updateTraining(ctx, queries, training)
	})
	if err != nil {
		httperr.InternalError("cannot-update-training", err, w, r)
		return
	}
}

func (h HttpServer) RejectRescheduleTraining(w http.ResponseWriter, r *http.Request) {
	trainingUUID := chi.URLParam(r, "trainingUUID")

	user, err := auth.UserFromCtx(r.Context())
	if err != nil {
		httperr.Unauthorised("no-user-found", err, w, r)
		return
	}

	err = h.db.RunTransaction(r.Context(), func(queries *sqlc.Queries) error {
		ctx := r.Context()

		training, err := getTraining(ctx, queries, trainingUUID)
		if err != nil {
			return errors.Wrap(err, "could not find training")
		}

		if training.MoveProposedBy == nil {
			return errors.New("training has no MoveProposedBy")
		}
		if *training.MoveProposedBy != "trainer" && training.UserUuid != user.UUID {
			return errors.Errorf("user '%s' cannot approve reschedule of user '%s'", user.UUID, training.UserUuid)
		}

		training.ProposedTime = nil

		return updateTraining(ctx, queries, training)
	})
	if err != nil {
		httperr.InternalError("cannot-update-training", err, w, r)
		return
	}
}

func (h HttpServer) rescheduleTraining(ctx context.Context, oldTime, newTime time.Time) error {
	oldTimeProto, err := ptypes.TimestampProto(oldTime)
	if err != nil {
		return errors.Wrap(err, "unable to convert time to proto timestamp")
	}

	newTimeProto, err := ptypes.TimestampProto(newTime)
	if err != nil {
		return errors.Wrap(err, "unable to convert time to proto timestamp")
	}

	_, err = h.trainerClient.UpdateHour(ctx, &trainer.UpdateHourRequest{
		Time:                 newTimeProto,
		HasTrainingScheduled: true,
		Available:            false,
	})
	if err != nil {
		return errors.Wrap(err, "unable to update trainer hour")
	}

	_, err = h.trainerClient.UpdateHour(ctx, &trainer.UpdateHourRequest{
		Time:                 oldTimeProto,
		HasTrainingScheduled: false,
		Available:            true,
	})
	if err != nil {
		return errors.Wrap(err, "unable to update trainer hour")
	}

	return nil
}
