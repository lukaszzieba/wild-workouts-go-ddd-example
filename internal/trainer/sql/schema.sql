CREATE SCHEMA trainer;

CREATE TABLE trainer.hours
(
    hour                   timestamptz PRIMARY KEY,
    available              boolean NOT NULL,
    has_training_scheduled boolean NOT NULL
);
