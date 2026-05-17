Gator is my solutionf of the guided project of Boot.dev with golang.

It required Go and Postgres installed and offers a CLI Programm to manage and access RSS Feeds and Posts.

You can install gator with `go install github.com/dancism/gator` from your shell.

An additional configuration file set up manually for the PSQL Connection is required for the usage.
The configuration file is called gatorconfig.json and is need to be stored under the home directory of your user.

Example usage of the configuration file:
`{"db_url":"postgres://username:@localhost:5432/gator?sslmode=disable","current_user_name":"username"}%`

Gator supports basic user management with the register and login commands

You can add and follow feeds with the addfeed and follow commands.

You can use the agg command with a time interval to constantly refresh the followed feeds for your user.

Once the agg command has been ran you can browse the most up to date posts via the browse command.
It defaults to showing the last 2 posts but you can define a custom amount of posts to show. 
