-- name: CreateSeason :one
INSERT INTO seasons (name, start_date, end_date)
VALUES ($1, $2, $3)
RETURNING id, name, start_date, end_date;
