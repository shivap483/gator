package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	_ "github.com/lib/pq"

	. "github.com/shivap483/gator/internal/config"
	"github.com/shivap483/gator/internal/database"
	"github.com/shivap483/gator/rss"

	. "github.com/shivap483/gator/types"
)

func main() {
	fmt.Println("Gator Application Started")
	cfg := ReadConfig()
	dbUrl := cfg.DbUrl
	db, errsql := sql.Open("postgres", dbUrl)
	if errsql != nil {
		fmt.Printf("Error opening database: %v\n", errsql)
		os.Exit(1)
	}
	defer db.Close()
	dbQueries := database.New(db)
	args := os.Args
	if len(args) < 2 {
		fmt.Println("No command provided. Usage: gator <command> [args]")
		// Exit the application if no command is provided
		os.Exit(1)
	}
	commandName := args[1]
	fmt.Printf("Received command: %s\n", commandName)
	commandArgs := args[2:]
	command := Command{Name: commandName, Args: commandArgs}

	s := State{Cfg: &cfg, Db: dbQueries}
	commands := map[string]func(*State, Command) error{
		"login":     loginHandler,
		"register":  registerHandler,
		"reset":     resetHandler,
		"users":     listAllUsersHandler,
		"agg":       aggHandler,
		"addfeed":   addFeedHandler,
		"feeds":     listAllFeedsHandler,
		"follow":    followHandler,
		"following": listAllFollowingHandler,
		"unfollow":  unfollowHandler,
		"browse":    browseHandler,
	}

	c := Commands{}
	// Wrap the selected handler with middleware and register it
	handlerFunc := commands[commandName]
	if handlerFunc == nil {
		fmt.Printf("Unknown command: %s\n", commandName)
		os.Exit(1)
	}
	wrapped := middlewareLoggedIn(handlerFunc)
	handler, err := c.Register(commandName, wrapped)
	if err != nil {
		fmt.Printf("Error registering command: %v\n", err)
		os.Exit(1)
	}
	err = handler(&s, command)
	if err != nil {
		fmt.Printf("Error running command: %v\n", err)
		os.Exit(1)
	}
}

func loginHandler(s *State, cmd Command) error {
	args := cmd.Args
	if len(args) == 0 {
		return fmt.Errorf("not enough arguments for login")
	}
	username := args[0]
	existingUser, err := s.Db.GetUserByName(context.Background(), username)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("user with name %s does not exist", username)
		}
		return fmt.Errorf("error checking user: %v", err)
	}
	fmt.Printf("Existing user found: %v\n", existingUser)
	// Implement your authentication logic here
	fmt.Printf("Logging in with username: %s\n", username)
	s.Cfg.SetUser(username)
	fmt.Printf("User %s has been set\n", username)
	return nil
}

func registerHandler(s *State, cmd Command) error {
	args := cmd.Args
	if len(args) == 0 {
		return fmt.Errorf("not enough arguments for register")
	}
	username := args[0]
	// Implement your registration logic here
	fmt.Printf("Registering user: %s\n", username)
	user := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
		Email:     username + "@example.com", // Placeholder, as email is not currently used
	}
	_, err := s.Db.GetUserByName(context.Background(), username)
	if err == nil {
		return fmt.Errorf("user with name %s already exists", username)
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("error checking existing user: %v", err)
	}
	// fmt.Printf("user object: %v", user)
	createdUser, err := s.Db.CreateUser(context.Background(), user)
	if err != nil {
		fmt.Printf("Error creating user: %v\n", err)
		return err
	}
	s.Cfg.SetUser(createdUser.Name)
	fmt.Printf("User %s has been set in config\n", createdUser.Name)
	fmt.Printf("User has been created: %v\n", createdUser)
	return nil
}

func resetHandler(s *State, cmd Command) error {
	err := s.Db.DeleteAllUsers(context.Background())
	if err != nil {
		fmt.Printf("Error resetting application state: %v\n", err)
		return err
	}
	fmt.Println("Resetting application state...")
	return nil
}

func listAllUsersHandler(s *State, cmd Command) error {
	users, err := s.Db.GetAllUsers(context.Background())
	if err != nil {
		fmt.Printf("Error fetching users: %v\n", err)
		return err
	}
	fmt.Println("Registered Users:")
	loggedInUser := s.Cfg.CurrentUserName
	for _, user := range users {
		if user.Name == loggedInUser {
			fmt.Printf("- %s (current)\n", user.Name)
		} else {
			fmt.Printf("- %s\n", user.Name)
		}
	}
	return nil
}

func aggHandler(s *State, cmd Command) error {
	time_between_reqs := cmd.Args[0]
	timeDuration, err := time.ParseDuration(time_between_reqs)
	if err != nil {
		fmt.Printf("Error parsing time duration: %v\n", err)
		return err
	}
	fmt.Printf("Collecting feeds every %vm%vs\n", timeDuration.Minutes(), timeDuration.Seconds())
	ticker := time.NewTicker(timeDuration)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

// 	feed, err := rss.FetchFeed(context.Background(), url)
// 	if err != nil {
// 		fmt.Printf("Error fetching feed: %v\n", err)
// 		return err
// 	}
// 	fmt.Printf("Fetched feed: %v\n", *feed)
// 	return nil
// }

func addFeedHandler(s *State, cmd Command) error {
	fmt.Println("Running addfeed command...")
	if len(cmd.Args) < 2 {
		return fmt.Errorf("not enough arguments for addfeed. Usage: gator addfeed <feed_name> <feed_url>")
	}
	currentUserName := s.Cfg.CurrentUserName
	if currentUserName == "" {
		return fmt.Errorf("no user is currently logged in")
	}
	currentUser, err := s.Db.GetUserByName(context.Background(), currentUserName)
	if err != nil {
		return fmt.Errorf("no user is currently logged in")
	}
	feedName := cmd.Args[0]
	feedURL := cmd.Args[1]
	_, err = rss.FetchFeed(context.Background(), feedURL)
	if err != nil {
		fmt.Printf("Error fetching feed: %v\n", err)
		return err
	}
	// fmt.Printf("Fetched feed: %v\n", *feed)

	createdFeed, err := s.Db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:          uuid.New(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Url:         feedURL,
		Name:        feedName,
		UserID:      currentUser.ID,
		LastUpdated: time.Now(),
	})
	if err != nil {
		fmt.Printf("Error creating feed in database: %v\n", err)
		return err
	}
	fmt.Printf("Created feed in database: %v\n", createdFeed)
	feedFollow, err := s.Db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser.ID,
		FeedID:    createdFeed.ID,
	})
	if err != nil {
		fmt.Printf("Error creating feed follow in database: %v\n", err)
		return err
	}
	fmt.Printf("Created feed follow in database: %v\n", feedFollow)
	return nil
}

func listAllFeedsHandler(s *State, cmd Command) error {
	fmt.Println("Running list feeds command...")
	currentUserName := s.Cfg.CurrentUserName
	if currentUserName == "" {
		return fmt.Errorf("no user is currently logged in")
	}
	feeds, err := s.Db.GetAllFeeds(context.Background())
	if err != nil {
		fmt.Printf("Error fetching feeds: %v\n", err)
		return err
	}
	for _, feed := range feeds {
		feedUser, err := s.Db.GetUserByID(context.Background(), feed.UserID)
		if err != nil {
			fmt.Printf("Error fetching user for feed %s: %v\n", feed.Name, err)
			continue
		}
		fmt.Printf("- %s\n", feed.Name)
		fmt.Printf("- %s\n", feedUser.Name)
	}
	return nil
}

func followHandler(s *State, cmd Command) error {
	fmt.Println("Running follow command...")
	if len(cmd.Args) < 1 {
		return fmt.Errorf("not enough arguments for follow. Usage: gator follow <feed_name>")
	}
	currentUserName := s.Cfg.CurrentUserName
	if currentUserName == "" {
		return fmt.Errorf("no user is currently logged in")
	}
	currentUser, err := s.Db.GetUserByName(context.Background(), currentUserName)
	if err != nil {
		return fmt.Errorf("no user is currently logged in")
	}
	url := cmd.Args[0]
	feedByUrl, err := s.Db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("feed with url %s does not exist", url)
		}
		return fmt.Errorf("error fetching feed by url: %v", err)
	}
	fmt.Printf("Feed found for url %s: %v\n", url, feedByUrl)
	feedFollow, err := s.Db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser.ID,
		FeedID:    feedByUrl.ID,
	})
	if err != nil {
		fmt.Printf("Error creating feed follow in database: %v\n", err)
		return err
	}
	fmt.Printf("Created feed follow in database: %v\n", feedFollow)
	return nil
}

func listAllFollowingHandler(s *State, cmd Command) error {
	fmt.Println("Running list following command...")
	currentUserName := s.Cfg.CurrentUserName
	if currentUserName == "" {
		return fmt.Errorf("no user is currently logged in")
	}
	currentUser, err := s.Db.GetUserByName(context.Background(), currentUserName)
	if err != nil {
		return fmt.Errorf("no user is currently logged in")
	}
	following, err := s.Db.GetFeedFollowsForUser(context.Background(), currentUser.ID)
	if err != nil {
		fmt.Printf("Error fetching following feeds: %v\n", err)
		return err
	}
	if len(following) == 0 {
		fmt.Println("You are not following any feeds.")
		return nil
	}
	fmt.Println("Feeds you are following:")
	for _, follow := range following {
		feed, err := s.Db.GetFeedById(context.Background(), follow.FeedID)
		if err != nil {
			fmt.Printf("Error fetching feed for follow %v: %v\n", follow, err)
			continue
		}
		fmt.Printf("- %s\n", feed.Name)
	}
	return nil
}

// middlewareLoggedIn wraps a command handler to ensure a user is logged in before executing
func middlewareLoggedIn(handler func(*State, Command) error) func(*State, Command) error {
	return func(s *State, cmd Command) error {
		currentUserName := s.Cfg.CurrentUserName
		if currentUserName == "" {
			return fmt.Errorf("no user is currently logged in")
		}
		// getUser, err := s.Db.GetUserByName(context.Background(), currentUserName)
		// if err != nil {
		// 	return fmt.Errorf("error fetching current user: %v", err)
		// }
		// if getUser.Name != user.Name {
		// 	return fmt.Errorf("current logged in user does not match expected user")
		// }
		return handler(s, cmd)
	}
}

func unfollowHandler(s *State, cmd Command) error {
	fmt.Println("Running unfollow command...")
	if len(cmd.Args) < 1 {
		return fmt.Errorf("not enough arguments for unfollow. Usage: gator unfollow <feed_name>")
	}
	currentUserName := s.Cfg.CurrentUserName
	if currentUserName == "" {
		return fmt.Errorf("no user is currently logged in")
	}
	currentUser, err := s.Db.GetUserByName(context.Background(), currentUserName)
	if err != nil {
		return fmt.Errorf("no user is currently logged in")
	}
	url := cmd.Args[0]
	feedByUrl, err := s.Db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("feed with url %s does not exist", url)
		}
		return fmt.Errorf("error fetching feed by url: %v", err)
	}
	fmt.Printf("Feed found for url %s: %v\n", url, feedByUrl)
	err = s.Db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: currentUser.ID,
		FeedID: feedByUrl.ID,
	})
	if err != nil {
		fmt.Printf("Error deleting feed follow in database: %v\n", err)
		return err
	}
	fmt.Printf("Unfollowed feed with url %s successfully\n", url)
	return nil
}

func scrapeFeeds(s *State) error {
	fmt.Println("Running scrape feeds command...")
	currentUser := s.Cfg.CurrentUserName
	if currentUser == "" {
		return fmt.Errorf("no user is currently logged in")
	}
	user, err := s.Db.GetUserByName(context.Background(), currentUser)
	if err != nil {
		return fmt.Errorf("error fetching current user: %v", err)
	}
	following, err := s.Db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		fmt.Printf("Error fetching following feeds: %v\n", err)
		return err
	}
	for _, follow := range following {
		feed, err := s.Db.GetFeedById(context.Background(), follow.FeedID)
		if err != nil {
			fmt.Printf("Error fetching feed for follow %v: %v\n", follow, err)
			continue
		}
		fmt.Printf("Scraping feed: %s (%s)\n", feed.Name, feed.Url)
		fetchedFeed, err := rss.FetchFeed(context.Background(), feed.Url)
		if err != nil {
			fmt.Printf("Error fetching feed %s: %v\n", feed.Name, err)
			continue
		}

		fmt.Printf("Fetched feed: %s with %d items\n", fetchedFeed.Channel.Title, len(fetchedFeed.Channel.Items))
		title, items := fetchedFeed.Channel.Title, fetchedFeed.Channel.Items
		fmt.Printf("Feed Title: %s\n", title)
		for _, item := range items {
			publishedAt, err := time.Parse(time.RFC1123, item.PubDate)
			if err != nil {
				fmt.Printf("Error parsing published date for item %s: %v\n", item.Title, err)
				continue
			}
			feedItem := database.CreatePostParams{
				ID:          uuid.New(),
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				Title:       item.Title,
				Description: item.Description,
				Url:         item.Link,
				PublishedAt: publishedAt,
				FeedID:      feed.ID,
			}
			createdItem, err := s.Db.CreatePost(context.Background(), feedItem)
			// if duplication error, skip and continue. If not duplication error, log and continue
			if err != nil {
				// Check if the error is a duplicate key error (PostgreSQL error code 23505)
				if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
					fmt.Printf("Duplicate item found in feed %s: %s\n", feed.Name, item.Title)
					continue
				}
				fmt.Printf("Error creating feed item in database: %v\n", err)
				continue
			}
			fmt.Printf("Created feed item in database: %v\n", createdItem)
			// fmt.Printf("- %s (%s)\n", item.Title, item.PubDate)
		}
		// Here you would typically update the feed's last fetched time and store new items in the database
		err = s.Db.MarkFeedFetched(context.Background(), feed.ID)
		if err != nil {
			fmt.Printf("Error updating last fetched time for feed %s: %v\n", feed.Name, err)
			continue
		}
		fmt.Printf("Updated last fetched time for feed %s\n", feed.Name)
	}
	return nil
}

func browseHandler(s *State, cmd Command) error {
	fmt.Println("Running browse command...")
	currentUser := s.Cfg.CurrentUserName
	limit := int32(2)
	if len(cmd.Args) > 0 {
		if parsed, err := strconv.Atoi(cmd.Args[0]); err == nil {
			limit = int32(parsed)
		}
	}
	if currentUser == "" {
		return fmt.Errorf("no user is currently logged in")
	}
	user, err := s.Db.GetUserByName(context.Background(), currentUser)
	if err != nil {
		return fmt.Errorf("error fetching current user: %v", err)
	}
	offset, err := s.Db.GetPostsForUserCount(context.Background(), user.ID)
	if err != nil {
		fmt.Printf("Error fetching post count for user %s: %v\n", currentUser, err)
		return err
	}
	fmt.Printf("Total posts available: %d\n", offset)
	if offset == 0 {
		fmt.Println("No posts available to browse.")
		return nil
	}
	posts, err := s.Db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
		Offset: int32(offset - limit),
	})
	if err != nil {
		fmt.Printf("Error fetching posts for user %s: %v\n", currentUser, err)
		return err
	}
	for _, post := range posts {
		fmt.Printf("- %s (%s)\n", post.Title, post.PublishedAt.Format(time.RFC1123))
	}
	return nil
	// following, err := s.Db.GetFeedFollowsForUser(context.Background(), user.ID)
	// if err != nil {
	// 	fmt.Printf("Error fetching following feeds: %v\n", err)
	// 	return err
	// }
	// for _, follow := range following {
	// 	feed, err := s.Db.GetFeedById(context.Background(), follow.FeedID)
	// 	if err != nil {
	// 		fmt.Printf("Error fetching feed for follow %v: %v\n", follow, err)
	// 		continue
	// 	}
	// 	fmt.Printf("Posts for feed: %s (%s)\n", feed.Name, feed.Url)
	// 	posts, err := s.Db.GetPostsForFeed(context.Background(), feed.ID)
	// 	if err != nil {
	// 		fmt.Printf("Error fetching posts for feed %s: %v\n", feed.Name, err)
	// 		continue
	// 	}
	// 	for _, post := range posts {
	// 		fmt.Printf("- %s (%s)\n", post.Title, post.PublishedAt.Format(time.RFC1123))
	// 	}
	// }
	// return nil
}
