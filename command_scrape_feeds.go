package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/tigra2k/gator/internal/config"
	"github.com/tigra2k/gator/internal/database"
	"github.com/tigra2k/gator/internal/rss"
)

func ScrapeFeed(s *config.StateCfg, url string) error {
	ctx := context.Background()
	feed, err := s.DB.GetFeedSearchUrl(ctx, url)
	if err != nil {
		return err
	}
	tn := time.Now()
	tsql := sql.NullTime{
		Time:  time.Now(),
		Valid: true,
	}
	mark := database.MarkFeedFetchedParams{
		UpdatedAt:     tn,
		LastFetchedAt: tsql,
		ID:            feed.ID,
	}
	feedUp, err := s.DB.MarkFeedFetched(ctx, mark)
	if err != nil {
		return err
	}
	channel_posts, err := rss.FetchFeed(ctx, feedUp.Url)
	if err != nil {
		return err
	}
	for _, item := range channel_posts.Channel.Item {
		title := sql.NullString{
			Valid:  true,
			String: item.Title,
		}
		descr := sql.NullString{
			Valid:  true,
			String: item.Description,
		}
		pt, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			continue
		}
		post := database.CreatePostParams{
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       title,
			Url:         item.Link,
			Description: descr,
			PublishedAt: pt,
			FeedID:      feed.ID,
		}
		_, err = s.DB.CreatePost(ctx, post)
		if err != nil {
			continue
		}
	}
	return nil
}
