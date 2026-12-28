-- name: GetTrainings :many
SELECT * FROM trainings.trainings
WHERE time >= $1
ORDER BY time;

-- name: GetTrainingsOfUser :many
SELECT * FROM trainings.trainings
WHERE time >= $1 AND user_uuid = $2
ORDER BY time;

-- name: GetTraining :one
SELECT * FROM trainings.trainings WHERE uuid = $1;

-- name: CountTrainingsAt :one
SELECT count(*) FROM trainings.trainings WHERE time = $1;

-- name: CreateTraining :exec
INSERT INTO trainings.trainings (uuid, user_uuid, user_name, time, notes)
VALUES ($1, $2, $3, $4, $5);

-- name: UpdateTraining :exec
UPDATE trainings.trainings
SET time = $2, notes = $3, proposed_time = $4, move_proposed_by = $5
WHERE uuid = $1;

-- name: DeleteTraining :exec
DELETE FROM trainings.trainings WHERE uuid = $1;
