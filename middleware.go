package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/adamtebah/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		if s.cfg.CurrentUserName == "" {
			return fmt.Errorf("no current user: log in or register first")
		}
		ctx := context.Background()
		user, err := s.db.GetUser(ctx, s.cfg.CurrentUserName)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("current user %q not found in database", s.cfg.CurrentUserName)
		}
		if err != nil {
			return fmt.Errorf("couldn't look up current user: %w", err)
		}
		return handler(s, cmd, user)
	}
}
