package main

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/pdawson/gator/internal/database"
	"strconv"
	"time"
)

// handlerHelp Shows a simple help message
func handlerHelp(s *State, cmd Command) error {
	fmt.Println("Gator help")
	fmt.Println("")
	fmt.Println("A demo project to aggregate rss feeds into a Postgres database.")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  help\t\t\tDisplay this help message")
	fmt.Println("  login\t\t\tLogin with a given username")
	fmt.Println("  register <username>\tRegister a new user")
	fmt.Println("  reset\t\t\tResets the database state")
	fmt.Println("  users\t\t\tList all users")
	fmt.Println("  agg\t\t\tAggregate RSS feeds and retrieve the posts")
	fmt.Println("  addfeed <url>\t\tAdds a feed to the database")
	fmt.Println("  feeds\t\t\tLists all feeds")
	fmt.Println("  follow <url>\t\tFollows a feed by its URL")
	fmt.Println("  following\t\tReturns a list of feeds you are following")
	fmt.Println("  unfollow <url>\tUnfollows a feed from your user")
	fmt.Println("  browse\t\tShows posts from feeds that your user is following")
	fmt.Println("")

	return nil
}

// handlerLogin Logs in the user, requires an account to have already.
// been created.
func handlerLogin(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("usage: gator login <username>")
	}

	user, err := s.dbQueries.GetUser(context.Background(), cmd.Args[0])
	if err != nil {
		return fmt.Errorf("user not found")
	}

	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Printf("Logged in as %s <%s>\n", user.Name, user.ID)

	return nil
}

// handlerRegister Register a new user account with the given username.
func handlerRegister(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("usage: gator register <username>")
	}

	user, err := s.dbQueries.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
	})

	if err != nil {
		return fmt.Errorf("register failed: %v", err)
	}

	if err := s.cfg.SetUser(cmd.Args[0]); err != nil {
		return err
	}

	fmt.Printf("User created: %v\n", user)

	return nil
}

// handlerReset Resets the database state by removing all users.
func handlerReset(s *State, cmd Command) error {
	if err := s.dbQueries.DeleteUsers(context.Background()); err != nil {
		return err
	}

	fmt.Println("reset succeeded")

	return nil
}

// handlerUsers Return a list of users.
func handlerUsers(s *State, cmd Command) error {
	users, err := s.dbQueries.GetUsers(context.Background())
	if err != nil {
		return err
	}

	for _, user := range users {
		isCurrent := user.Name == s.cfg.CurrentUserName
		if isCurrent {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil
}

// handlerAgg Aggregates the registered RSS feeds and retrieves any posts
// from them.
func handlerAgg(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("usage: gator agg <time_between_reqs>")
	}

	interval, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("invalid interval: %v", err)
	}

	fmt.Printf("collecting feeds every %v\n", interval)

	ticker := time.NewTicker(interval)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			return err
		}
	}
}

// handlerAddFeed Adds a new feed by its URL
func handlerAddFeed(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("usage: gator addfeed <name> <url>")
	}

	name := cmd.Args[0]
	url := cmd.Args[1]

	record, err := s.dbQueries.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})

	if err != nil {
		return err
	}

	_, err = s.dbQueries.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    record.ID,
	})

	if err != nil {
		return fmt.Errorf("feed follow failed: %v", err)
	}

	fmt.Printf("feed created: %v\n", record)

	return nil
}

// handlerFeeds Return a list of registered feeds
func handlerFeeds(s *State, cmd Command) error {
	feeds, err := s.dbQueries.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		user, err := s.dbQueries.FindUser(context.Background(), feed.UserID)
		if err != nil {
			return err
		}

		fmt.Printf("* %s (%s) - %s\n", feed.Name, feed.Url, user.Name)
	}

	return nil
}

// handlerFollow Follows an already registered feed by its url
func handlerFollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("usage: gator follow <url>")
	}

	feed, err := s.dbQueries.FindFeedByUrl(context.Background(), cmd.Args[0])
	if err != nil {
		return fmt.Errorf("feed not found, try creating it")
	}

	feedFollow, err := s.dbQueries.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})

	if err != nil {
		return err
	}

	fmt.Printf("following %s <%s>", feedFollow.FeedName, feedFollow.UserName)

	return nil
}

// handlerFollowing returns a list of feeds which the user is following
func handlerFollowing(s *State, cmd Command, user database.User) error {
	feeds, err := s.dbQueries.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Printf("* %s\n", feed.FeedName)
	}

	return nil
}

// handlerUnfollow unfollows the user from a given feed
func handlerUnfollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("usage: gator unfollow <url>")
	}

	url := cmd.Args[0]
	err := s.dbQueries.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		Url:    url,
	})

	if err != nil {
		return err
	}

	fmt.Println("unfollowed feed")

	return nil
}

// handlerBrowse shows posts from the users followed feeds
func handlerBrowse(s *State, cmd Command, user database.User) error {
	limit := 2
	if len(cmd.Args) > 0 {
		conv, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return err
		}

		limit = conv
	}

	posts, err := s.dbQueries.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})

	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Printf("* %s\n", post.Title)
	}

	return nil
}
