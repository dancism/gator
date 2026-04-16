package main

import (
	"fmt"
	"os"

	"github.com/dancism/gator/internal/config"
)

type state struct {
	conf *config.Config
}

type command struct {
	name        string
	description string
	args        []string
	//callback    func(state, string) error
}

type commands struct {
	commands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	//This method runs a given command with the provided state if it exists.
	if s != nil {
		c.commands[cmd.name](s, cmd)
	} else {
		return fmt.Errorf("Empty state")
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	//This method registers a new handler function for a command name.
	c.commands[name] = f
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("No username Provided\n")
		os.Exit(1)
	}
	err := s.conf.SetUser(cmd.args[1])
	if err != nil {
		return err
	}
	fmt.Printf("User %v has been set\n", cmd.args[1])
	return nil
}

var commandos commands

func main() {
	conf := config.Read()
	status := state{&conf}

	commandos.commands = make(map[string]func(*state, command) error)
	commandos.register("login", handlerLogin)

	args := os.Args
	if len(args) < 2 {
		fmt.Println("Not enough arguments were provided")
		os.Exit(1)
	} else if len(args) < 3 {
		fmt.Println("A username is required")
		os.Exit(1)
	} else {
		var comm = command{name: os.Args[1], args: os.Args[1:]}
		commandos.run(&status, comm)
	}
	//fmt.Println(conf.CurrentUserName, conf.DbURL)
	//conf.SetUser("danimani")
	//conf = config.Read()
	//fmt.Println(conf.CurrentUserName, conf.DbURL)
}
