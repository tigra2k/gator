package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tigra2k/gator/internal/config"
	"github.com/tigra2k/gator/internal/database"
	"golang.org/x/term"
)

func handlerBrowse(s *config.StateCfg, cmd command, usr database.User) error {
	// terminal initialization
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		fmt.Println("... not a terminal.")
		return errors.New("error: ... not a terminal")
	}
	oldStateTerm, err := term.GetState(fd)
	if err != nil {
		panic(err)
	}
	defer term.Restore(fd, oldStateTerm)
	term.MakeRaw(fd)

	var limit int32 = 2
	if len(cmd.Args) != 1 {
		fmt.Printf("the limit is set at 2 \r\n")
	} else {
		conv, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			fmt.Println("Enter to number\r\n")
			os.Exit(1)
		}
		limit = int32(conv)
	}
	ctx := context.Background()
	gpup := database.GetPostsUserParams{
		Name:   usr.Name,
		Limit:  limit,
		Offset: 0,
	}
	posts, err := s.DB.GetPostsUser(ctx, gpup)
	if err != nil {
		fmt.Printf("%s\r\n", err)
		os.Exit(1)
	}
	postsCount, err := s.DB.CountPostsUser(ctx, usr.Name)
	if err != nil {
		fmt.Printf("%s\r\n", err)
		return err
	}

	var counter int64 = 1

	pages := postsCount / int64(limit)

	pagesSt := PagesStatistic{
		PostsCount: postsCount,
		Pages:      pages,
		CurPage:    counter,
	}

	displayPosts(posts, &pagesSt)
	for {

		var buf [1]byte
		_, err := os.Stdin.Read(buf[:])
		if err != nil {
			panic(err)
		}
		key := buf[0]

		if key == 'q' {
			fmt.Printf("Quitting...\r\n")
			break
		}
		if key == 'n' {
			counter += 1
			gpup.Offset = limit * int32(counter)
			ps, err := s.DB.GetPostsUser(ctx, gpup)
			pagesSt.CurPage += 1
			displayPosts(ps, &pagesSt)
			if err != nil {
				fmt.Printf("%s\r\n", err)
				os.Exit(1)
			}

		}
		if key == 'p' {
			counter -= 1
			if counter < 1 {
				counter = 1
			}

			gpup.Offset = limit * int32(counter)
			ps, err := s.DB.GetPostsUser(ctx, gpup)
			if err != nil {
				fmt.Printf("%s\r\n", err)
				os.Exit(1)
			}

			pagesSt.CurPage -= 1
			displayPosts(ps, &pagesSt)

		}
	}

	return nil
}

type PagesStatistic struct {
	PostsCount int64
	Pages      int64
	CurPage    int64
}

func displayPosts(posts []database.GetPostsUserRow, page *PagesStatistic) {
	fmt.Print("\x1b[2J\x1b[H")

	for index, item := range posts {
		fmt.Printf("%s\r\n", strings.Repeat("-", 40))
		fmt.Printf("Num: %d\r\n", index+1)
		fmt.Printf("Create At: %s\r\n", item.CreatedAt.Format(time.ANSIC))
		fmt.Printf("Title: %s\r\n", item.Title)
		fmt.Printf("Pub: %s\r\n", item.PublishedAt.Format(time.ANSIC))
		fmt.Printf("Link: %s\r\n", item.Url)
		fmt.Printf("Description: %s\r\n", item.Description.String)
	}
	fmt.Printf("\033[44m \033[30m posts - %d | all pages - %d | current page %d \033[0m\r\n", page.PostsCount, page.Pages, page.CurPage)
	fmt.Printf("\033[44m \033[30m q - quit | n - next  | p - prev page\033[0m\r\n")
}
