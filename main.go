package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"

	c "github.com/alexlangev/rss-aggregator/internal/config"
	"github.com/alexlangev/rss-aggregator/internal/database"
)

type state struct {
	cfg *c.Config
	db  *database.Queries
}

func main() {
	cfg, err := c.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DbUrl)
	dbQueries := database.New(db)

	programState := state{
		cfg: &cfg,
		db:  dbQueries,
	}

	m := make(map[string]func(*state, command) error)
	cmds := commands{
		registeredCommands: m,
	}

	// register handlers
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerListFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	args := os.Args
	if len(args) <= 1 {
		log.Fatal("Usage: cli <command> [args...]")
		fmt.Println("missing cli command")
	}

	com := command{
		name: args[1],
		args: args[2:],
	}

	err = cmds.run(&programState, com)
	if err != nil {
		fmt.Println("error when running command: ", err)
		os.Exit(1)
	}
}
