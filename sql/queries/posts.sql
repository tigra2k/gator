-- name: CreatePost :one
INSERT INTO posts (created_at, updated_at, title, url, description,published_at,feed_id)
VALUES (
  $1,
  $2,
  $3,
  $4,
  $5,
  $6,
  $7
  ) RETURNING *;

-- name: GetPostsUser :many
SELECT  p.id, 
        p.created_at,
        p.updated_at,
        p.title,
        p.url, 
        p.description,
        p.published_at 
FROM posts as p  
INNER JOIN feed_follows as ff ON (p.feed_id = ff.feed_id)
INNER JOIN users as u ON (ff.user_id = u.id)
WHERE u.name = $1 ORDER BY  p.created_at ASC limit $2 OFFSET $3;

-- name: CountPostsUser :one
SELECT  count(p.id)
FROM posts as p  
INNER JOIN feed_follows as ff ON (p.feed_id = ff.feed_id)
INNER JOIN users as u ON (ff.user_id = u.id)
WHERE u.name = $1;

