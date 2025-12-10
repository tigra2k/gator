package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/tigra2k/gator/internal/config"
	"github.com/tigra2k/gator/internal/database"
)

func handlerAddFeed(s *config.StateCfg, cmd command, usr database.User) error {
	if len(cmd.Args) != 2 {
		fmt.Println("incorrect number of arguments")
		os.Exit(1)
	}
	ctx := context.Background()
	nameCh := cmd.Args[0]
	URLch := cmd.Args[1]
	feedParam := database.CreateFeedParams{
		Name:      nameCh,
		UserID:    usr.ID,
		UpdatedAt: time.Now(),
		CreatedAt: time.Now(),
		Url:       URLch,
	}
	feed, err := s.DB.CreateFeed(ctx, feedParam)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	ffArgs := database.CreateFeedFollowParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    usr.ID,
		FeedID:    feed.ID,
	}
	_, err = s.DB.CreateFeedFollow(ctx, ffArgs)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("Name:", feed.Name)
	fmt.Println("URL:", feed.Url)
	fmt.Println("User", usr.Name)
	return nil
}
