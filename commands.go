package main

import (
	"fmt"
	"log"
)

type command struct {
	Name      string
	Arguments []string
}

type commands struct {
	cmdName map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	command, ok := c.cmdName[cmd.Name]
	if !ok {
		return fmt.Errorf("invalid command")
	}

	return command(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	if _, ok := c.cmdName[name]; ok {
		log.Fatalf("command name already taken")
	}

	c.cmdName[name] = f
}
