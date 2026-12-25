package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/alexlangev/rss-aggregator/internal/database"
)

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("usage: %s <name> <url>", cmd.name)
	}

	// get user if from db
	dbUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)

	createFeedArgs := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    dbUser.ID,
	}
	dbFeed, err := s.db.CreateFeed(context.Background(), createFeedArgs)
	if err != nil {
		return err
	}

	// temp print fields
	fmt.Println(dbFeed)

	return nil
}
