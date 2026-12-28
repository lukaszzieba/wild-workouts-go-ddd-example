package main

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/sqlc"
	"github.com/deepmap/oapi-codegen/pkg/types"
	"github.com/go-chi/render"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type db struct {
	pool *pgxpool.Pool
}

func (d db) queries() *sqlc.Queries {
	return sqlc.New(d.pool)
}

func (d db) DateModel(ctx context.Context, dateToFind time.Time) (Date, error) {
	day := dateToFind.UTC().Truncate(time.Hour * 24)

	hours, err := d.queries().GetHoursOfDate(ctx, day)
	if err != nil {
		return Date{}, err
	}

	date := Date{
		Date: types.Date{Time: day},
	}
	for _, hour := range hours {
		addHour(&date, hour)
	}

	date = setDefaultAvailability(date)

	return date, nil
}

func addHour(date *Date, hour sqlc.Hour) {
	date.Hours = append(date.Hours, Hour{
		Available:            hour.Available,
		HasTrainingScheduled: hour.HasTrainingScheduled,
		Hour:                 hour.Hour,
	})
	if hour.Available && !hour.HasTrainingScheduled {
		date.HasFreeHours = true
	}
}

func (d db) GetDates(ctx context.Context, params *GetTrainerAvailableHoursParams) ([]Date, error) {
	dates, err := d.QueryDates(params, ctx)
	if err != nil {
		return nil, err
	}
	dates = addMissingDates(params, dates)

	for _, date := range dates {
		sort.Slice(date.Hours, func(i, j int) bool { return date.Hours[i].Hour.Before(date.Hours[j].Hour) })
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i].Date.Before(dates[j].Date.Time) })

	return dates, nil
}

func (d db) QueryDates(params *GetTrainerAvailableHoursParams, ctx context.Context) ([]Date, error) {
	hours, err := d.queries().GetHoursBetweenDates(ctx, sqlc.GetHoursBetweenDatesParams{
		DateFrom: params.DateFrom,
		DateTo:   params.DateTo,
	})
	if err != nil {
		return nil, err
	}

	var dates []Date

	// hours are sorted, so all hours of one date are next to each other
	for _, hour := range hours {
		day := hour.Hour.Truncate(time.Hour * 24)

		if len(dates) == 0 || !dates[len(dates)-1].Date.Equal(day) {
			dates = append(dates, Date{
				Date: types.Date{Time: day},
			})
		}
		addHour(&dates[len(dates)-1], hour)
	}

	for i := range dates {
		dates[i] = setDefaultAvailability(dates[i])
	}

	return dates, nil
}

func (d db) SaveModel(ctx context.Context, date Date) error {
	return pgx.BeginFunc(ctx, d.pool, func(tx pgx.Tx) error {
		queries := sqlc.New(tx)

		for _, hour := range date.Hours {
			err := queries.SaveHour(ctx, sqlc.SaveHourParams{
				Hour:                 hour.Hour,
				Available:            hour.Available,
				HasTrainingScheduled: hour.HasTrainingScheduled,
			})
			if err != nil {
				return err
			}
		}

		return nil
	})
}

const (
	week = time.Hour * 24 * 7

	weeksAllowedToSet = 6
)

func (d db) UpdateAvailability(r *http.Request, availabilityToSet bool) error {
	hourUpdate := &HourUpdate{}
	if err := render.Decode(r, hourUpdate); err != nil {
		return errors.Wrap(err, "unable to decode request")
	}

	hoursByDates := map[time.Time][]time.Time{}
	for _, hour := range hourUpdate.Hours {
		if !hour.Round(time.Hour).Equal(hour) {
			return errors.Errorf("hour should be a full hour, but is %s", hour)
		}

		if hour.After(time.Now().Add(week * weeksAllowedToSet)) {
			return errors.Errorf("schedule can be only set for next %d weeks", weeksAllowedToSet)
		}
		if hour.Before(time.Now().Truncate(time.Hour * 24)) {
			return errors.New("cannot set schedule for past")
		}
		if hour.UTC().Hour() > maxHour || hour.UTC().Hour() < minHour {
			return errors.Errorf("hour must be between %d and %d UTC", minHour, maxHour)
		}

		date := hour.Truncate(time.Hour * 24)
		if _, ok := hoursByDates[date]; !ok {
			hoursByDates[date] = []time.Time{}
		}

		hoursByDates[date] = append(hoursByDates[date], hour)
	}

	for dateToFind, hours := range hoursByDates {
		date, err := d.DateModel(r.Context(), dateToFind)
		if err != nil {
			return errors.Wrapf(err, "unable to get data model for %s", dateToFind)
		}

		for _, hour := range hours {
			date, err = setAvailability(hour, date, availabilityToSet)
			if err != nil {
				return errors.Wrapf(err, "unable to set availability of %s %s", hour, date.Date)
			}
		}

		if err := d.SaveModel(r.Context(), date); err != nil {
			return errors.Wrapf(err, "unable to save %s", dateToFind)
		}
	}

	return nil
}

func setAvailability(hourUpdate time.Time, date Date, availabilityToSet bool) (Date, error) {
	found := false

	for i := range date.Hours {
		if date.Hours[i].Hour.Equal(hourUpdate) {
			if date.Hours[i].HasTrainingScheduled && (availabilityToSet == false) {
				return Date{}, errors.New("it is training already scheduled, cannot make not available")
			}

			date.Hours[i].Available = availabilityToSet
			found = true
		}
	}
	if !found {
		newHour := Hour{
			Available: availabilityToSet,
			Hour:      hourUpdate,
		}
		date.Hours = append(date.Hours, newHour)
	}

	return date, nil
}
