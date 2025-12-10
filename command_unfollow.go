package main

import (
	"context"
	"errors"

	"github.com/tigra2k/gator/internal/config"
	"github.com/tigra2k/gator/internal/database"
)

func handlerUnfollow(s *config.StateCfg, cmd command, usr database.User) error {
	if len(cmd.Args) != 1 {
		return errors.New("incorrect number of parameters")
	}
	ctx := context.Background()
	arg := database.UnfollowFeedParams{
		Name: usr.Name,
		Url:  cmd.Args[0],
	}
	err := s.DB.UnfollowFeed(ctx, arg)
	if err != nil {
		return err
	}
	return nil
}
