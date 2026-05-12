CREATE TABLE IF NOT EXISTS columns (
    id        TEXT PRIMARY KEY,
    title     TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS tasks (
    id          TEXT PRIMARY KEY,
    text        TEXT NOT NULL,
    column_id   TEXT NOT NULL REFERENCES columns(id),
    description TEXT NOT NULL DEFAULT '',
    done        BOOLEAN NOT NULL DEFAULT FALSE
);
