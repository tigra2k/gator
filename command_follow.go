package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/tigra2k/gator/internal/config"
	"github.com/tigra2k/gator/internal/database"
)

func handlerFollow(s *config.StateCfg, cmd command, usr database.User) error {
	if len(cmd.Args) != 1 {
		fmt.Println("error: one parameter is expected")
		os.Exit(1)
	}
	ctx := context.Background()
	url := cmd.Args[0]
	fmt.Println(url)
	feed, err := s.DB.GetFeedSearchUrl(ctx, cmd.Args[0])
	if err != nil {
		fmt.Println("error: this url not found")
	}
	ffArg := database.CreateFeedFollowParams{
		UserID:    usr.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	list_follows, err := s.DB.CreateFeedFollow(ctx, ffArg)
	if err != nil {
		fmt.Println(err)
	}
	for _, line := range list_follows {
		fmt.Println(line.UserName, " ", line.FeedName)
		if err != nil {
			fmt.Println(err)
		}
	}
	return nil
}
