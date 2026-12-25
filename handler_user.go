package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/alexlangev/rss-aggregator/internal/config"
	c "github.com/alexlangev/rss-aggregator/internal/config"
	"github.com/alexlangev/rss-aggregator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.name)
	}

	uName := cmd.args[0]

	dbUser, err := s.db.GetUser(context.Background(), uName)
	if err != nil {
		return err
	}

	err = c.SetUser(*s.cfg, dbUser.Name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("Username %s was set\n", uName)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.name)
	}

	uName := cmd.args[0]
	id := uuid.New()
	time := time.Now()
	args := database.CreateUserParams{
		ID:        id,
		CreatedAt: time,
		UpdatedAt: time,
		Name:      uName,
	}

	dbUser, err := s.db.CreateUser(context.Background(), args)
	if err != nil {
		return err
	}

	s.cfg.CurrentUserName = dbUser.Name
	err = config.Write(*s.cfg)
	if err != nil {
		return err
	}

	return nil
}

func handlerUsers(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	currentUser := s.cfg.CurrentUserName

	pStr := ""

	for _, u := range users {
		if u.Name == currentUser {
			pStr += fmt.Sprintf(" * %s (current)\n", u.Name)
			continue
		}
		pStr += fmt.Sprintf(" * %s\n", u.Name)
	}

	fmt.Println(pStr)

	return nil
}
