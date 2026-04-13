package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"github.com/Ondroidd/gator/internal/config"
	"github.com/Ondroidd/gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	db     *database.Queries
	config *config.Config
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, dbErr := s.db.GetUser(context.Background(), s.config.CurrentUserName)
		if dbErr != nil {
			return dbErr
		}

		return handler(s, cmd, user)

	}
}

func main() {
	// read the config file
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v\n", err)
	}

	// get the db url from the config file
	dbURL := cfg.DbUrl

	// Open a connection to the database
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("error opening db connection: %v\n", err)
	}
	defer db.Close()

	//
	dbQueries := database.New(db)

	//
	cfgState := state{
		db:     dbQueries,
		config: &cfg,
	}

	// initialize the commands struct
	commands := commands{cmdName: make(map[string]func(*state, command) error)}

	// register commands
	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerListUsers)
	commands.register("agg", handlerAggregate)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("feeds", handlerFeeds)
	commands.register("follow", middlewareLoggedIn(handlerFollowFeed))
	commands.register("following", middlewareLoggedIn(handlerFollowing))
	commands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	commands.register("browse", middlewareLoggedIn(handlerBrowse))

	// parse the cli arguments
	cliArguments := os.Args
	if len(cliArguments) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
	}

	commandName := cliArguments[1]
	args := cliArguments[2:]

	cmd := command{Name: commandName, Arguments: args}

	// run a command
	err = commands.run(&cfgState, cmd)
	if err != nil {
		log.Fatal(err)
	}

}
