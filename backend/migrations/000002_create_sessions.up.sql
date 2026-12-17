BEGIN;

CREATE TABLE sessions (
    id         text PRIMARY KEY,
    nickname   text NOT NULL,
    created_at timestamptz NOT NULL
);

COMMIT;
