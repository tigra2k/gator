package main

import (
	"context"
	"fmt"
	"os"

	"github.com/tigra2k/gator/internal/config"
	"github.com/tigra2k/gator/internal/database"
)

func handlerFollowing(s *config.StateCfg, cmd command, usr database.User) error {
	ctx := context.Background()
	feeds_follow, err := s.DB.GetFeedFollowsForUser(ctx, usr.Name)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for _, v := range feeds_follow {
		fmt.Println(v.FeedName)
	}
	return nil
}
