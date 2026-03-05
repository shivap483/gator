package types

import "fmt"

type Command struct {
	Name        string
	Description string
	Args        []string
	// Callback    func([]string) error
}

type Commands struct {
	commands map[string]func(*State, Command) error
}

func (c *Commands) Run(s *State, cmd Command) error {
	if handler, exists := c.get(cmd.Name); exists {
		return handler(s, cmd)
	}
	return nil
}

func (c *Commands) Register(name string, handler func(*State, Command) error) (func(*State, Command) error, error) {
	if handler == nil {
		return nil, fmt.Errorf("handler for command %s cannot be nil", name)
	}
	if c.commands == nil {
		c.commands = make(map[string]func(*State, Command) error)
	}
	if _, exists := c.commands[name]; exists {
		return nil, fmt.Errorf("command %s already registered", name)
	}
	c.commands[name] = handler
	return handler, nil
}

func (c *Commands) get(name string) (func(*State, Command) error, bool) {
	if handler, exists := c.commands[name]; exists {
		return handler, true
	}
	return nil, false
}
