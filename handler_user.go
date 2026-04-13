package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Ondroidd/gator/internal/database"
	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}

	name := cmd.Arguments[0]

	_, dbErr := s.db.GetUser(context.Background(), name)
	if dbErr != nil {
		return fmt.Errorf("unknown user: %w", dbErr)
	}

	err := s.config.SetUser(name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("user %s successfully set.\n", s.config.CurrentUserName)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("usage: %v <name>", cmd.Name)
	}

	name := cmd.Arguments[0]

	userParams := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name,
	}

	user, dbErr := s.db.CreateUser(context.Background(), userParams)
	if dbErr != nil {
		return fmt.Errorf("couldn't create user: %w", dbErr)
	}

	err := s.config.SetUser(name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("user %s successfully created\n", name)
	printUser(user)
	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.Arguments) != 0 {
		return fmt.Errorf("'%s' takes no arguments", cmd.Name)
	}

	dbErr := s.db.DeleteUsers(context.Background())
	if dbErr != nil {
		return fmt.Errorf("error deleting entries from the users table: %w", dbErr)
	}

	fmt.Printf("All entries from the users table successfully deleted\n")
	return nil
}

func handlerListUsers(s *state, cmd command) error {
	if len(cmd.Arguments) != 0 {
		return fmt.Errorf("'%s' takes no arguments", cmd.Name)
	}

	users, dbErr := s.db.GetUsers(context.Background())
	if dbErr != nil {
		return fmt.Errorf("error fetching entries from the users table: %w", dbErr)
	}

	for _, user := range users {
		if s.config.CurrentUserName == user.Name {
			fmt.Printf("* %v (current)\n", user.Name)
		} else {
			fmt.Printf("* %v\n", user.Name)
		}
	}

	return nil
}

func printUser(user database.User) {
	fmt.Printf(" * ID:      %v\n", user.ID)
	fmt.Printf(" * Name:    %v\n", user.Name)
}
