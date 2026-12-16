package main

import (
	"errors"
)

type command struct {
	name string
	args []string
}

// holds all the commands the CLI can handle
type commands struct {
	// maps the commands to their handlers
	registeredCommands map[string]func(*state, command) error
}

// runs the provided command with the state if it exists
func (c commands) run(s *state, cmd command) error {
	handler, ok := c.registeredCommands[cmd.name]
	if !ok {
		return errors.New("command not supported")
	}

	err := handler(s, cmd)
	if err != nil {
		return err
	}

	return nil
}

// registers a new handler function for a command name
func (c *commands) register(name string, f func(*state, command) error) error {
	c.registeredCommands[name] = f

	return nil
}
