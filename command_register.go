package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/tigra2k/gator/internal/config"
	"github.com/tigra2k/gator/internal/database"
)

func handlerRegister(s *config.StateCfg, cmd command) error {
	id := uuid.New()
	fmt.Println(id)
	fmt.Printf("%T", id)
	fmt.Println(cmd.Args)

	args := database.CreateUserParams{
		ID:        id,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
	}
	ctx := context.Background()
	usr, err := s.DB.CreateUser(ctx, args)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if err = s.Conf.SetUser(usr.Name); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(usr.Name)
	return nil
}
