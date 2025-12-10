package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tigra2k/gator/internal/config"
	"github.com/tigra2k/gator/internal/database"
)

func handlerBrowse(s *config.StateCfg, cmd command, usr database.User) error {
	var limit int32 = 2
	if len(cmd.Args) != 1 {
		fmt.Println("the limit is set at 2 ")
	} else {
		conv, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			fmt.Println("Enter to number")
			os.Exit(1)
		}
		limit = int32(conv)
	}
	ctx := context.Background()
	gpup := database.GetPostsUserParams{
		Name:  usr.Name,
		Limit: limit,
	}
	posts, err := s.DB.GetPostsUser(ctx, gpup)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for index, item := range posts {
		fmt.Println(strings.Repeat("-", 40))
		fmt.Println("Num: ", index+1)
		fmt.Println("Create At: ", item.CreatedAt.Format(time.ANSIC))
		fmt.Println("Title: ", item.Title)
		fmt.Println("Pub: ", item.PublishedAt.Format(time.ANSIC))
		fmt.Println("Link: ", item.Url)
		fmt.Println("Description :", item.Description.String)
	}
	return nil
}
