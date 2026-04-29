package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/dancism/gator/internal/config"
	"github.com/dancism/gator/internal/database"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type state struct {
	conf *config.Config
	db   *database.Queries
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
		fmt.Printf("No username Provided\n")
		os.Exit(1)
	}
	if _, err := s.db.GetUser(context.Background(), cmd.args[1]); err != nil {
		fmt.Printf("No such user with name: %s registerd\n", cmd.args[1])
		os.Exit(1)
	}
	err := s.conf.SetUser(cmd.args[1])
	if err != nil {
		return err
	}
	fmt.Printf("User %v has been set\n", cmd.args[1])
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		fmt.Printf("No username Provided\n")
		os.Exit(1)
	}
	username := cmd.args[1]
	var empty_user database.User
	user, err := s.db.GetUser(context.Background(), username)
	if user != empty_user {
		fmt.Printf("User already registered\n")
		os.Exit(1)
	}

	id := uuid.New()
	created_at := time.Now()
	updated_at := time.Now()

	s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        id,
		Name:      username,
		CreatedAt: sql.NullTime{Time: created_at, Valid: true},
		UpdatedAt: sql.NullTime{Time: updated_at, Valid: true},
	})

	err = s.conf.SetUser(cmd.args[1])
	if err != nil {
		return err
	}
	fmt.Printf("User %v has registered and been set\n", cmd.args[1])
	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) > 1 {
		fmt.Printf("Too many arguments\n")
		os.Exit(1)
	}
	if err := s.db.DropUsers(context.Background()); err != nil {
		fmt.Printf("Could not reset users table, error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Users table has been dropped\n")
	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	if len(cmd.args) > 1 {
		fmt.Printf("Too many arguments\n")
		os.Exit(1)
	}
	if users, err := s.db.GetUsers(context.Background()); err != nil {
		fmt.Printf("Could not get users from table, error: %v\n", err)
		os.Exit(1)
	} else {
		for _, v := range users {
			if s.conf.CurrentUserName == v {
				fmt.Printf("* %v (current)\n", v)
			} else {
				fmt.Printf("* %v\n", v)
			}
		}
	}
	return nil
}

var commandos commands

func main() {
	conf := config.Read()
	status := state{&conf, nil}
	db, err := sql.Open("postgres", status.conf.DbURL)
	if err != nil {
		fmt.Printf("DB Connection cannot be established\n")
		os.Exit(1)
	}
	dbQueries := database.New(db)
	status = state{&conf, dbQueries}

	commandos.commands = make(map[string]func(*state, command) error)
	commandos.register("login", handlerLogin)
	commandos.register("register", handlerRegister)
	commandos.register("reset", handlerReset)
	commandos.register("users", handlerGetUsers)

	args := os.Args
	if len(args) < 2 {
		fmt.Println("Not enough arguments were provided")
		os.Exit(1)
	} else if (args[1] != "reset") && (args[1] != "users") && (len(args) < 3) {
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
