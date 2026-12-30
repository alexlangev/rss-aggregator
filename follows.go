package main

import (
	"context"
	"fmt"
	"time"

	"github.com/alexlangev/rss-aggregator/internal/database"
	"github.com/google/uuid"
)

// follow command, takes url
func handlerFollow(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s", cmd.name)
	}
	url := cmd.args[0]

	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), url)

	args := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	ffr, err := s.db.CreateFeedFollow(context.Background(), args)
	if err != nil {
		return err
	}

	fmt.Println("feed follow %s created for user %s", ffr.FeedName, user.Name)

	return nil
}

func GetFeed(s state, url string) (database.Feed, error) {
	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return database.Feed{}, err
	}

	return feed, nil
}

func GetFeedFollowsForUser(s state) ([]database.FeedFollow, error) {
	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return nil, err
	}

	ff, err := s.db.UserFeeds(context.Background(), user.ID)
	if err != nil {
		return nil, err
	}

	return ff, nil
}

func handlerFollowing(s *state, cmd command) error {
	// print all the names of the feeds the current user is following
	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}
	uName := s.cfg.CurrentUserName

	ff, err := GetFeedFollowsForUser(*s)
	if err != nil {
		return err
	}

	fmt.Printf("%s follows:\n", uName)
	for _, f := range ff {
		feed, err := s.db.GetFeedById(context.Background(), f.FeedID)
		if err != nil {
			return err
		}
		fmt.Println("- ", feed.Name)
	}

	return nil
}
