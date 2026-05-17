package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/dancism/gator/internal/config"
	"github.com/dancism/gator/internal/database"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/microcosm-cc/bluemonday"
	"github.com/omeid/pgerror"
)

var p = bluemonday.StripTagsPolicy()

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

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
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

	_, err = s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        id,
		Name:      username,
		CreatedAt: sql.NullTime{Time: created_at, Valid: true},
		UpdatedAt: sql.NullTime{Time: updated_at, Valid: true},
	})
	if err != nil {
		return err
	}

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
	if err := s.db.DropFeeds(context.Background()); err != nil {
		fmt.Printf("Could not reset feeds table, error: %v\n", err)
		os.Exit(1)
	}
	if err := s.db.DropFeedFollows(context.Background()); err != nil {
		fmt.Printf("Could not reset feed_follows table, error: %v\n", err)
		os.Exit(1)
	}
	if err := s.db.DropPosts(context.Background()); err != nil {
		fmt.Printf("Could not reset posts table, error: %v\n", err)
		os.Exit(1)
	}
	err := s.conf.ResetUser()
	if err != nil {
		return err
	}
	fmt.Printf("Users, feeds, feed_follows and posts tables have been dropped\n")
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
	} else if len(users) == 0 {
		fmt.Printf("no users registered\n")
	} else {
		for _, v := range users {
			if s.conf.CurrentUserName == v.Name {
				fmt.Printf("* %v (current)\n", v.Name)
			} else {
				fmt.Printf("* %v\n", v.Name)
			}
		}
	}
	return nil
}

func handlerFetchFeed(s *state, cmd command) error {
	if len(cmd.args) < 2 {
		fmt.Printf("Not enough arguments\n")
		os.Exit(1)
	}
	time_between_reqs := cmd.args[1]
	dur, err := time.ParseDuration(time_between_reqs)
	if err != nil {
		return err
	}
	fmt.Printf("Collecting feeds every %v\n", dur)
	ticker := time.NewTicker(dur)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
	// fmt.Printf("Post within feed %v:\n", feed.Channel.Title)
	// fmt.Println("------------")
	// for _, v := range feed.Channel.Item {
	// 	fmt.Printf("%-64s | %-16s\n", v.Title, v.PubDate)
	// 	//fmt.Printf("%v\n", v.Description)
	// }
	return nil
}

func scrapeFeeds(s *state) error {
	const layout = "Mon, 2 Jan 2006 15:04:05 -0700"
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	posts, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		fmt.Printf("error fetching feed: %v\n", err)
	}
	fmt.Printf("Saving Post to DB\n")
	fmt.Println("------------")
	for _, v := range posts.Channel.Item {
		id := uuid.New()
		created_at := time.Now()
		updated_at := time.Now()

		published, err := time.Parse(layout, v.PubDate)
		if err != nil {
			fmt.Printf("could not parse time: %v\n", err)
			os.Exit(1)
		}

		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          id,
			CreatedAt:   sql.NullTime{Time: created_at, Valid: true},
			UpdatedAt:   sql.NullTime{Time: updated_at, Valid: true},
			Title:       sql.NullString{String: v.Title, Valid: true},
			Url:         v.Link,
			Description: sql.NullString{String: v.Description, Valid: true},
			PublishedAt: sql.NullTime{Time: published, Valid: true},
			FeedID:      uuid.NullUUID{UUID: feed.ID, Valid: true},
		})
		if err != nil {
			if e := pgerror.UniqueViolation(err); e != nil {
				fmt.Println("Duplicate key found.")
			} else {
				fmt.Printf("error saving post: %v\n", err)
				os.Exit(1)
			}
		}
		err = s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{ID: feed.ID, UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true}})
		if err != nil {
			fmt.Printf("error marking feed fetched: %v\n", err)
		}
	}
	return nil
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	client := &http.Client{}
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		fmt.Println("error making the request to the feed url")
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("error making the request to the feed url")
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	f := RSSFeed{}
	err = xml.Unmarshal(body, &f)
	data := &f
	data.Channel.Title = html.UnescapeString(f.Channel.Title)
	data.Channel.Description = html.UnescapeString(f.Channel.Description)
	//data.Channel.Description = xml.UnescapeString(f.Channel.Description)
	for i, v := range data.Channel.Item {
		data.Channel.Item[i].Title = html.UnescapeString(v.Title)
		data.Channel.Item[i].Description = html.UnescapeString(v.Description)
	}
	return data, nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		fmt.Printf("Not enough arguments provided\n")
		os.Exit(1)
	}

	name := cmd.args[1]
	url := cmd.args[2]
	var empty_url database.Feed
	feed, err := s.db.GetFeed(context.Background(), url)
	if feed != empty_url {
		fmt.Printf("Feed already added\n")
		os.Exit(1)
	}
	id := uuid.New()
	created_at := time.Now()
	updated_at := time.Now()

	_, err = s.db.AddFeed(context.Background(), database.AddFeedParams{
		ID:        id,
		Name:      name,
		CreatedAt: sql.NullTime{Time: created_at, Valid: true},
		UpdatedAt: sql.NullTime{Time: updated_at, Valid: true},
		Url:       url,
		UserID:    uuid.NullUUID{UUID: user.ID, Valid: true},
	})
	if err != nil {
		fmt.Printf("Adding feed not possible\n")
		fmt.Println(err)
		os.Exit(1)
	}

	feed, err = s.db.GetFeed(context.Background(), url)

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: sql.NullTime{Time: created_at, Valid: true},
		UpdatedAt: sql.NullTime{Time: updated_at, Valid: true},
		UserID:    uuid.NullUUID{UUID: user.ID, Valid: true},
		FeedID:    uuid.NullUUID{UUID: feed.ID, Valid: true},
	})
	if err != nil {
		fmt.Printf("Follow not possible\n")
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("Feed %v has been added and followed by the user %v\n", cmd.args[1], user.Name)
	return nil
}

func handlerFollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		fmt.Printf("Not enough arguments provided\n")
		os.Exit(1)
	}

	var empty_url database.Feed
	feed, err := s.db.GetFeed(context.Background(), cmd.args[1])
	if feed == empty_url {
		fmt.Printf("Feed not found\n")
		os.Exit(1)
	}
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	follows, err := s.db.GetFeedFollowsForUser(context.Background(), uuid.NullUUID{UUID: user.ID, Valid: true})
	for _, v := range follows {
		if v.FeedID.UUID == feed.ID {
			fmt.Printf("Feed already followed by %v\n", s.conf.CurrentUserName)
			return nil
		}
	}

	id := uuid.New()
	created_at := time.Now()
	updated_at := time.Now()

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        id,
		CreatedAt: sql.NullTime{Time: created_at, Valid: true},
		UpdatedAt: sql.NullTime{Time: updated_at, Valid: true},
		UserID:    uuid.NullUUID{UUID: user.ID, Valid: true},
		FeedID:    uuid.NullUUID{UUID: feed.ID, Valid: true},
	})
	if err != nil {
		fmt.Printf("Follow not possible, perhaps already follwong feed\n")
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("Feed %v has been followed by the user %v\n", feed.Name, user.Name)
	return nil
}

func handlerUnfollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		fmt.Printf("Not enough arguments provided\n")
		os.Exit(1)
	}

	var empty_url database.Feed
	feed, err := s.db.GetFeed(context.Background(), cmd.args[1])
	if feed == empty_url {
		fmt.Printf("Feed not found\n")
		os.Exit(1)
	}
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	follows, err := s.db.GetFeedFollowsForUser(context.Background(), uuid.NullUUID{UUID: user.ID, Valid: true})
	for _, v := range follows {
		if v.FeedID.UUID == feed.ID {
			s.db.UnfollowFeed(context.Background(), database.UnfollowFeedParams{
				UserID: uuid.NullUUID{UUID: user.ID, Valid: true},
				FeedID: v.FeedID,
			})
			fmt.Printf("Feed with URL: %v unfollowed by user: %v\n", v.Url, s.conf.CurrentUserName)
			return nil
		}
	}
	fmt.Printf("Feed with URL: %v could NOT be unfollowed by user: %v, perhaps already unfollowed\n", cmd.args[1], s.conf.CurrentUserName)
	return nil
}

func handlerListFeeds(s *state, cmd command) error {
	if len(cmd.args) > 2 {
		fmt.Printf("Too many arguments provided\n")
		os.Exit(1)
	}
	feeds, err := s.db.ListFeeds(context.Background())
	if err != nil {
		fmt.Printf("error querrying db: %v", err)
		os.Exit(1)
	}
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		fmt.Printf("Could not get users from table, error: %v\n", err)
		os.Exit(1)
	}
	if len(feeds) == 0 {
		fmt.Println("No Feeds in the database")
		return nil
	}
	fmt.Println("Feeds in the database:")
	for _, v := range feeds {
		for _, k := range users {
			if k.ID == v.UserID.UUID {
				fmt.Printf("%-16s | %-48s | %-12s |\n", v.Name, v.Url, k.Name)
			}
		}
	}
	return nil
}

func handlerListFollows(s *state, cmd command, user database.User) error {
	if len(cmd.args) > 2 {
		fmt.Printf("Too many arguments provided\n")
		os.Exit(1)
	}
	follows, err := s.db.GetFeedFollowsForUser(context.Background(), uuid.NullUUID{UUID: user.ID, Valid: true})
	if len(follows) == 0 {
		fmt.Println("No Feeds followed by current user")
		return nil
	} else if err != nil {
		return err
	}

	fmt.Printf("Feeds followed by %v in the database:\n", s.conf.CurrentUserName)
	for _, v := range follows {
		fmt.Printf("%-16s | %-48s | %-12s\n", v.Name_2, v.Url, v.Name)
	}
	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	var customLimit int
	var posts []database.GetPostsForUserRow
	var err error

	if len(cmd.args) >= 2 {
		customLimit, err = strconv.Atoi(cmd.args[1])
		if err != nil {
			fmt.Printf("Could convert limit: %v\n", err)
			os.Exit(1)
		}
	}
	if customLimit != 0 {
		posts, err = s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{UserID: uuid.NullUUID{UUID: user.ID, Valid: true}, Limit: int32(customLimit)})
		if err != nil {
			fmt.Printf("Could get posts: %v\n", err)
			os.Exit(1)
		}
	} else {
		posts, err = s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{UserID: uuid.NullUUID{UUID: user.ID, Valid: true}, Limit: 2})
		if err != nil {
			fmt.Printf("Could get posts: %v\n", err)
			os.Exit(1)
		}
	}
	for _, v := range posts {
		fmt.Printf("Title: %-32s\n\nDescription: %-48s\nPublication Date: %-12s |\n", v.Title.String, p.Sanitize(v.Description.String), v.PublishedAt.Time)
	}
	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		if len(s.conf.CurrentUserName) == 0 {
			fmt.Println("No user is currently logged in")
			os.Exit(1)
		}
		user, err := s.db.GetUser(context.Background(), s.conf.CurrentUserName)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		return handler(s, cmd, user)
	}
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
	commandos.register("agg", handlerFetchFeed)
	//commandos.register("addfeed", handlerAddFeed)
	commandos.register("feeds", handlerListFeeds)
	commandos.register("follow", middlewareLoggedIn(handlerFollowFeed))
	commandos.register("following", middlewareLoggedIn(handlerListFollows))
	commandos.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commandos.register("unfollow", middlewareLoggedIn(handlerUnfollowFeed))
	commandos.register("browse", middlewareLoggedIn(handlerBrowse))
	//commandos.register("scrape", scrapeFeeds)

	args := os.Args
	if len(args) < 2 {
		fmt.Println("Not enough arguments were provided")
		os.Exit(1)
	} else if (args[1] == "login") && (len(args) < 3) || (args[1] == "register") && (len(args) < 3) {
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
