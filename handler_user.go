package main

import (
	"fmt"

	c "github.com/alexlangev/rss-aggregator/internal/config"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		fmt.Errorf("usage: %s <name>", cmd.name)
	}

	// set the user to the giver username
	uName := cmd.args[0]
	err := c.SetUser(*s.cfg, uName)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("Username %s was set\n", uName)
	return nil
}
