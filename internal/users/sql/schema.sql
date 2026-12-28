CREATE SCHEMA users;

CREATE TABLE users.users
(
    id            uuid PRIMARY KEY,
    email         text    NOT NULL UNIQUE,
    password_hash text    NOT NULL,
    display_name  text    NOT NULL,
    role          text    NOT NULL,
    balance       integer NOT NULL DEFAULT 0,
    last_ip       text    NOT NULL DEFAULT ''
);
