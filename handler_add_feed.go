package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/alexlangev/rss-aggregator/internal/database"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("usage: %s <name> <url>", cmd.name)
	}

	createFeedArgs := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    user.ID,
	}
	dbFeed, err := s.db.CreateFeed(context.Background(), createFeedArgs)
	if err != nil {
		return err
	}

	ffrow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    dbFeed.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Created %s\n", ffrow.FeedName)

	return nil
}
