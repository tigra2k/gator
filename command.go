package main

import (
	"errors"

	"github.com/tigra2k/gator/internal/config"
)

type command struct {
	Name string
	Args []string
}
type Handler func(s *config.StateCfg, cmd command) error

type commands struct {
	Handler map[string]Handler
}

func (c *commands) run(s *config.StateCfg, cmd command) error {
	f, exists := c.Handler[cmd.Name]
	if !exists {
		return errors.New("command not found")
	}
	return f(s, cmd)
}

func (c *commands) register(name string, f func(s *config.StateCfg, cmd command) error) {
	c.Handler[name] = f
}
