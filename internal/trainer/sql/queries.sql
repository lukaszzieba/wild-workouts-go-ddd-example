-- name: GetHoursOfDate :many
SELECT * FROM trainer.hours
WHERE date_trunc('day', hour, 'UTC') = sqlc.arg(date)::timestamptz
ORDER BY hour;

-- name: GetHoursBetweenDates :many
SELECT * FROM trainer.hours
WHERE date_trunc('day', hour, 'UTC') >= sqlc.arg(date_from)::timestamptz
  AND date_trunc('day', hour, 'UTC') <= sqlc.arg(date_to)::timestamptz
ORDER BY hour;

-- name: SaveHour :exec
INSERT INTO trainer.hours (hour, available, has_training_scheduled)
VALUES ($1, $2, $3)
ON CONFLICT (hour) DO UPDATE
    SET available              = excluded.available,
        has_training_scheduled = excluded.has_training_scheduled;

-- name: CountDates :one
SELECT count(DISTINCT date_trunc('day', hour, 'UTC')) FROM trainer.hours;
