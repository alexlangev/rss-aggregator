package main

import (
	"context"
	"fmt"
)

func handlerListFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, f := range feeds {
		name, err := s.db.GetUserName(context.Background(), f.UserID)
		if err != nil {
			return err
		}

		fmt.Printf("Feed: %s\n Url: %s\n user name:%s,", f.Name, f.Url, name)
	}

	return nil
}
