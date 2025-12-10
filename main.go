package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/tigra2k/gator/internal/config"
	"github.com/tigra2k/gator/internal/database"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error  reading config: %v", err)
	}
	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	dbQueries := database.New(db)

	stateCFG := config.StateCfg{
		Conf:      &cfg,
		DB:        dbQueries,
		IsRunning: true,
	}
	cmd := commands{}
	cmd.Handler = make(map[string]Handler)
	cmd.register("login", handlerLogin)
	cmd.register("register", handlerRegister)
	cmd.register("reset", handlerReset)
	cmd.register("users", handlerGetUsers)
	cmd.register("agg", middlewareLoggedIn(handlerAgg))
	cmd.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmd.register("feeds", handlerGetFeeds)
	cmd.register("follow", middlewareLoggedIn(handlerFollow))
	cmd.register("following", middlewareLoggedIn(handlerFollowing))
	cmd.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmd.register("browse", middlewareLoggedIn(handlerBrowse))
	if len(os.Args) < 2 {
		fmt.Println(errors.New("command not found"))
		os.Exit(1)
	}
	getCmd := command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}
	err = cmd.run(&stateCFG, getCmd)
	if err != nil {
		fmt.Println(err)
	}
}
