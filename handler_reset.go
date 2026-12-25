package main

import (
	"context"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}

	err := s.db.ResetUser(context.Background())
	if err != nil {
		return err
	}

	fmt.Println("Reset users succesful!")

	return nil
}
