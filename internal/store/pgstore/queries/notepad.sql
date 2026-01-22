-- name: CreateNote :one
INSERT INTO notepad(title, content)
VALUES ($1, $2)
RETURNING id;

-- name: ListNotes :many
SELECT * FROM notepad
ORDER BY 1 DESC;

-- name: GetNoteById :one
SELECT * FROM notepad
WHERE id = $1;

