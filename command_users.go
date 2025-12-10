package main

import (
	"context"
	"fmt"
	"os"

	"github.com/tigra2k/gator/internal/config"
)

func handlerGetUsers(s *config.StateCfg, cmd command) error {
	ctx := context.Background()
	usrs, err := s.DB.GetUsers(ctx)
	if err != nil {
		fmt.Println("users not found")
		os.Exit(1)
	}

	for _, v := range usrs {
		if v.Name != s.Conf.CurrentUserName {
			fmt.Println("*", v.Name)
		} else {
			fmt.Println("*", v.Name, "(current)")
		}
	}
	return nil
}
