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

	ffrow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    dbUser.ID,
		FeedID:    dbFeed.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Created %s\n", ffrow.FeedName)

	return nil
}
