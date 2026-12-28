package main

import (
	"context"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/client"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/genproto/users"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/users/sqlc"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

func loadFixtures(db db) {
	start := time.Now()
	logrus.Debug("Waiting for users service")

	working := client.WaitForUsersService(time.Minute * 30)
	if !working {
		logrus.Error("Users gRPC service is not up")
		return
	}

	logrus.WithField("after", time.Now().Sub(start)).Debug("Users service is available")

	var attendeeUUIDs []string
	var err error
	for {
		attendeeUUIDs, err = createUsers(db)
		if err == nil {
			logrus.Debug("Users created")
			break
		}

		logrus.WithError(err).Warn("Unable to create users")
		time.Sleep(10 * time.Second)
	}

	for {
		err = setAttendeeTrainingsAmount(attendeeUUIDs)
		if err == nil {
			break
		}

		logrus.WithError(err).Warn("Unable to set users credits")
		time.Sleep(10 * time.Second)
	}

	logrus.WithField("after", time.Now().Sub(start)).Debug("Users fixtures loaded")
}

func createUsers(db db) ([]string, error) {
	var attendeeUUIDs []string

	usersToCreate := []struct {
		UUID        string
		Email       string
		DisplayName string
		Role        string
	}{
		{
			UUID:        "7c1f0b0e-6d0b-4a55-9a8e-0d5f4d1f0001",
			Email:       "trainer@threedots.tech",
			DisplayName: "Trainer",
			Role:        "trainer",
		},
		{
			UUID:        "7c1f0b0e-6d0b-4a55-9a8e-0d5f4d1f0002",
			Email:       "attendee@threedots.tech",
			DisplayName: "Mariusz Pudzianowski",
			Role:        "attendee",
		},
		{
			UUID:        "7c1f0b0e-6d0b-4a55-9a8e-0d5f4d1f0003",
			Email:       "attendee2@threedots.tech",
			DisplayName: "Arnold Schwarzenegger",
			Role:        "attendee",
		},
	}

	for _, user := range usersToCreate {
		passwordHash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
		if err != nil {
			return nil, errors.Wrap(err, "unable to hash password")
		}

		err = db.queries().CreateUserIfNotExists(context.Background(), sqlc.CreateUserIfNotExistsParams{
			ID:           user.UUID,
			Email:        user.Email,
			PasswordHash: string(passwordHash),
			DisplayName:  user.DisplayName,
			Role:         user.Role,
		})
		if err != nil {
			return nil, errors.Wrap(err, "unable to create user")
		}

		if user.Role == "attendee" {
			attendeeUUIDs = append(attendeeUUIDs, user.UUID)
		}
	}

	return attendeeUUIDs, nil
}

func setAttendeeTrainingsAmount(attendeeUUIDs []string) error {
	usersClient, usersClose, err := client.NewUsersClient()
	if err != nil {
		logrus.WithError(err).Error("Unable to set trainings amount")
	}
	defer usersClose()

	for _, attendeeUUID := range attendeeUUIDs {
		resp, err := usersClient.GetTrainingBalance(context.Background(), &users.GetTrainingBalanceRequest{
			UserId: attendeeUUID,
		})
		if err != nil {
			return err
		}

		if resp.Amount > 0 {
			logrus.WithFields(logrus.Fields{
				"attendee_uuid": attendeeUUID,
				"credits":       resp.Amount,
			}).Debug("Attendee have credits already")
			continue
		}

		_, err = usersClient.UpdateTrainingBalance(context.Background(), &users.UpdateTrainingBalanceRequest{
			UserId:       attendeeUUID,
			AmountChange: 20,
		})
		if err != nil {
			return err
		}

		logrus.WithField("attendee_uuid", attendeeUUID).Debug("Credits set to attendee")
	}

	return nil
}
