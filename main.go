package main

import (
	"fmt"
	"log"
	"os"

	c "github.com/alexlangev/rss-aggregator/internal/config"
)

type state struct {
	cfg *c.Config
}

func main() {
	cfg, err := c.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	programState := state{
		cfg: &cfg,
	}

	m := make(map[string]func(*state, command) error)
	cmds := commands{
		registeredCommands: m,
	}

	// register handlers
	cmds.register("login", handlerLogin)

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
