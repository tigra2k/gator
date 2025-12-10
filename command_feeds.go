package main

import (
	"context"
	"fmt"
	"os"

	"github.com/tigra2k/gator/internal/config"
)

func handlerGetFeeds(s *config.StateCfg, cmd command) error {
	ctx := context.Background()
	LFEEDS, err := s.DB.ListFeeds(ctx)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for _, v := range LFEEDS {
		fmt.Printf("%20s | %40s | %25s\n", v.Feedname, v.Feedurl, v.Username)
	}
	return nil
}
