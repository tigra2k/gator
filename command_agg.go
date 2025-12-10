package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/tigra2k/gator/internal/config"
	"github.com/tigra2k/gator/internal/database"
)

func handlerAgg(s *config.StateCfg, cmd command, usr database.User) error {
	if len(cmd.Args) != 1 {
		fmt.Println("\033[31merror: one argument expected\033[0m")
		os.Exit(1)
	}
	TimeBetweenReqs, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		fmt.Println("\033[31m", err, "\033[0m")
		os.Exit(1)
	}
	fmt.Println("Collection feeds every", TimeBetweenReqs)
	ctx := context.Background()

	ticker := time.NewTicker(TimeBetweenReqs)
	for ; ; <-ticker.C {
		feed, err := s.DB.GetNextFeedToFetch(ctx, usr.Name)
		if err != nil {
			return err
		}
		ScrapeFeed(s, feed.Url)
	}
}
