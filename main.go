package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/pdawson/gator/internal/database"
	"github.com/pdawson/gator/internal/rss"
	"os"
	"time"
)

var cmds Commands

func init() {
	cmds = Commands{
		Handlers: make(map[string]func(*State, Command) error),
	}

	cmds.register("help", handlerHelp)
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))
}

func main() {
	s, err := NewState()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	cmd := os.Args[1:]
	if len(cmd) == 0 {
		fmt.Println("no command given")
		fmt.Println("")

		_ = cmds.run(s, Command{Name: "help", Args: []string{}})

		os.Exit(1)
	}

	c := Command{
		Name: cmd[0],
		Args: cmd[1:],
	}

	err = cmds.run(s, c)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func middlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {
	return func(s *State, cmd Command) error {
		user, err := s.dbQueries.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("not logged in")
		}

		return handler(s, cmd, user)
	}
}

func scrapeFeeds(s *State) error {
	feed, err := s.dbQueries.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	err = s.dbQueries.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		return err
	}

	contents, err := rss.FetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	fmt.Printf("> %s\n", contents.Channel.Title)

	for _, item := range contents.Channel.Item {
		if item.Title == "" {
			continue
		}

		publishTime, err := time.Parse(time.RFC1123Z, item.PubDate)

		post, err := s.dbQueries.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: sql.NullString{String: item.Description, Valid: item.Description != ""},
			PublishedAt: sql.NullTime{Time: publishTime, Valid: err == nil},
			FeedID:      feed.ID,
		})

		if err != nil {
			fmt.Printf("Failed to create post: %v", err)
			continue
		}

		fmt.Printf("* %s - %v\n", post.Title, post.PublishedAt)
	}

	fmt.Println()

	return nil
}
