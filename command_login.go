package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/tigra2k/gator/internal/config"
)

func handlerLogin(s *config.StateCfg, cmd command) error {
	if len(cmd.Args) != 1 {
		fmt.Println(errors.New("incorrect number of parameters"))
		os.Exit(1)

	}
	if !s.IsRunning {
		return errors.New("config is not available")
	}
	username := cmd.Args[0]
	cfg, err := config.Read()
	if err != nil {
		return err
	}
	ctx := context.Background()
	usr, err := s.DB.GetUser(ctx, username)
	if err != nil {
		fmt.Printf("user %s not found\n", username)
		os.Exit(1)
	}

	err = cfg.SetUser(usr.Name)
	if err != nil {
		fmt.Println(err)
		return err
	}
	fmt.Println("user has been set ", cfg.CurrentUserName)
	return nil
}
