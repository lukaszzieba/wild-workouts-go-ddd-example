CREATE SCHEMA trainings;

CREATE TABLE trainings.trainings
(
    uuid             uuid PRIMARY KEY,
    user_uuid        uuid        NOT NULL,
    user_name        text        NOT NULL,
    time             timestamptz NOT NULL,
    notes            text        NOT NULL,
    proposed_time    timestamptz,
    move_proposed_by text
);
