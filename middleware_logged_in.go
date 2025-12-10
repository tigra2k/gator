package main

import (
	"context"
	"fmt"
	"os"

	"github.com/tigra2k/gator/internal/config"
	"github.com/tigra2k/gator/internal/database"
)

func middlewareLoggedIn(Handler func(s *config.StateCfg, cmd command, user database.User) error) func(*config.StateCfg, command) error {
	return func(s *config.StateCfg, cmd command) error {
		usr, err := s.DB.GetUser(context.Background(), s.Conf.CurrentUserName)
		if err != nil {
			fmt.Println("User not login")
			os.Exit(1)
		} else {
			fmt.Printf("user %s logged\n", usr.Name)
		}
		return Handler(s, cmd, usr)
	}
}
