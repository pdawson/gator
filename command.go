package main

import "fmt"

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	Handlers map[string]func(*State, Command) error
}

func (c *Commands) register(name string, handler func(*State, Command) error) {
	c.Handlers[name] = handler
}

func (c *Commands) run(s *State, cmd Command) error {
	if c.Handlers[cmd.Name] == nil {
		return fmt.Errorf("unknown command: %s", cmd.Name)
	}

	return c.Handlers[cmd.Name](s, cmd)
}
