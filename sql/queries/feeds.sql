-- name: CreateFeed :one
INSERT INTO feeds(name,url,user_id,created_at,updated_at)
VALUES (
  $1,
  $2,
  $3,
  $4,
  $5
  )RETURNING *;

-- name: ListFeeds :many
SELECT f.id         as FEEDID,
       f.name       as FEEDNAME,
       f.url        as FEEDUrl,
       f.user_id    as FEEDUserID,
       f.created_at as FEEDCreatedAt,
       f.updated_at as FEEDUpdatedAt,
       u.id         as USERID,
       u.created_at as USERCreatedAt,
       u.updated_at as USERUpdatedAt,
       u.name       as USERName
  FROM feeds as f left join users as u on (f.user_id = u.id);

-- name: ListUserFeeds :many
SELECT * FROM feeds WHERE user_id=$1;

-- name: GetFeedSearchUrl :one
SELECT * FROM feeds WHERE url=$1;

-- name: GEtFeedSearchName :one
SELECT * FROM feeds WHERE name=$1;

-- name: MarkFeedFetched :one
UPDATE feeds SET updated_at=$1, last_fetched_at=$2 WHERE id=$3 RETURNING *;

-- name: GetNextFeedToFetch :one
SELECT feeds.id,feeds.name,feeds.url,feeds.created_at,feeds.updated_at,last_fetched_at FROM feeds
INNER JOIN feed_follows AS ff ON  (feeds.id = ff.feed_id) 
INNER JOIN users AS u ON (ff.user_id = u.id)
WHERE u.name=$1
ORDER BY last_fetched_at ASC NULLS FIRST limit 1;
