-- name: CreateTeam :one
INSERT INTO teams (season_id, name)
VALUES ($1, $2)
RETURNING id, season_id, name;

-- name: GetTeamsBySeasonID :many
SELECT id, season_id, name
FROM teams
WHERE season_id = $1
ORDER BY id;

-- name: UpdateTeam :one
UPDATE teams
SET 
    season_id = $2,
    name = $3
WHERE id = $1
RETURNING id, season_id, name;

