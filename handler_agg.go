package main

import (
	"context"
	"fmt"
)

func handlerAgg(s *state, cmd command) error {
	// temporaty
	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}

	// temp hardcoded url
	rssFeed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}

	fmt.Println(rssFeed)

	return nil
}
