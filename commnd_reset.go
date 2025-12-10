package main

import (
	"context"
	"fmt"

	"github.com/tigra2k/gator/internal/config"
)

func handlerReset(s *config.StateCfg, cmd command) error {
	ctx := context.Background()
	s.DB.DeleteUsers(ctx)
	fmt.Println("The users table has been cleared")
	return nil
}
