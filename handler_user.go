package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/adamtebah/gator/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}
	name := cmd.Args[0]

	_, err := s.db.GetUser(context.Background(), name)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("user %q does not exist", name)
	}
	if err != nil {
		return fmt.Errorf("couldn't look up user: %w", err)
	}

	err = s.cfg.SetUser(name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Println("User switched successfully!")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}
	name := cmd.Args[0]

	ctx := context.Background()
	_, err := s.db.GetUser(ctx, name)
	if err == nil {
		return fmt.Errorf("user with name %q already exists", name)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("couldn't check user: %w", err)
	}

	user, err := s.db.CreateUser(ctx, database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	})
	if err != nil {
		return fmt.Errorf("couldn't create user: %w", err)
	}

	err = s.cfg.SetUser(name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("User %q was created successfully.\n", name)
	log.Printf("user: %+v", user)
	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("usage: %s", cmd.Name)
	}

	ctx := context.Background()
	if err := s.db.DeleteAllUsers(ctx); err != nil {
		return fmt.Errorf("couldn't reset users: %w", err)
	}

	fmt.Println("Users reset successfully!")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("usage: %s", cmd.Name)
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't list users: %w", err)
	}

	current := s.cfg.CurrentUserName
	for _, u := range users {
		line := "* " + u.Name
		if u.Name == current {
			line += " (current)"
		}
		fmt.Println(line)
	}
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("usage: %s <name> <url>", cmd.Name)
	}
	feedName := cmd.Args[0]
	feedURL := cmd.Args[1]

	ctx := context.Background()
	feed, err := s.db.CreateFeed(ctx, database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      feedName,
		Url:       feedURL,
		UserID:    user.ID,
	})
	if err != nil {
		return fmt.Errorf("couldn't create feed: %w", err)
	}

	_, err = s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("couldn't create feed follow: %w", err)
	}

	fmt.Printf("Feed created:\n  id:         %s\n  created_at: %s\n  updated_at: %s\n  name:       %s\n  url:        %s\n  user_id:    %s\n",
		feed.ID, feed.CreatedAt, feed.UpdatedAt, feed.Name, feed.Url, feed.UserID)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("usage: %s", cmd.Name)
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't list feeds: %w", err)
	}

	for _, f := range feeds {
		fmt.Printf("* %s\n  %s\n  created by %s\n", f.FeedName, f.Url, f.UserName)
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <url>", cmd.Name)
	}
	feedURL := cmd.Args[0]

	ctx := context.Background()
	feed, err := s.db.GetFeedByUrl(ctx, feedURL)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("no feed with url %q", feedURL)
	}
	if err != nil {
		return fmt.Errorf("couldn't look up feed: %w", err)
	}

	row, err := s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return fmt.Errorf("you are already following %q", feed.Name)
		}
		return fmt.Errorf("couldn't follow feed: %w", err)
	}

	fmt.Printf("Feed: %s\nUser: %s\n", row.FeedName, row.UserName)
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <url>", cmd.Name)
	}
	feedURL := cmd.Args[0]

	ctx := context.Background()
	feed, err := s.db.GetFeedByUrl(ctx, feedURL)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("no feed with url %q", feedURL)
	}
	if err != nil {
		return fmt.Errorf("couldn't look up feed: %w", err)
	}

	n, err := s.db.DeleteFeedFollow(ctx, database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("couldn't unfollow feed: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("you are not following %q", feed.Name)
	}

	fmt.Printf("Unfollowed %q (%s)\n", feed.Name, feed.Url)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("usage: %s", cmd.Name)
	}

	ctx := context.Background()
	follows, err := s.db.GetFeedFollowsForUser(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("couldn't list follows: %w", err)
	}

	for _, f := range follows {
		fmt.Println(f.FeedName)
	}
	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	switch len(cmd.Args) {
	case 0:
	case 1:
		n, err := strconv.Atoi(cmd.Args[0])
		if err != nil || n < 1 {
			return fmt.Errorf("usage: %s [limit]", cmd.Name)
		}
		limit = n
	default:
		return fmt.Errorf("usage: %s [limit]", cmd.Name)
	}

	ctx := context.Background()
	posts, err := s.db.GetPostsForUser(ctx, database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("couldn't list posts: %w", err)
	}

	for _, p := range posts {
		line := fmt.Sprintf("* %s\n  %s\n  source: %s", p.Title, p.Url, p.FeedName)
		if p.PublishedAt.Valid {
			line += fmt.Sprintf("\n  published: %s", p.PublishedAt.Time.UTC().Format(time.RFC3339))
		}
		fmt.Println(line)
	}
	return nil
}