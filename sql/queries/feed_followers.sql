-- name: CreateFeedFollow :many
WITH inserted_feed_follows AS (
  INSERT INTO feed_follows (created_at,updated_at, user_id,feed_id) VALUES ($1,$2,$3,$4) RETURNING *
) 
SELECT inserted_feed_follows.*,
    feeds.name AS feed_name,
    users.name AS user_name 
  FROM inserted_feed_follows
  INNER JOIN users ON (inserted_feed_follows.user_id = users.id)
  INNER JOIN feeds ON (inserted_feed_follows.feed_id = feeds.id);

-- name: GetFeedFollowsForUser :many
SELECT u.name as user_name ,f.name as feed_name, f.url as feed_url  from feed_follows AS ff 
INNER JOIN users AS u ON (u.id = ff.user_id)
INNER JOIN feeds AS f ON (ff.feed_id = f.id) where u.name=$1;

-- name: UnfollowFeed :exec 
DELETE FROM feed_follows
WHERE user_id IN (
SELECT user_id FROM users WHERE users.name=$1
) AND feed_id IN (
  SELECT feed_id FROM feeds WHERE feeds.url=$2);

