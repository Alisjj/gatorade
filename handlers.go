package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"gator/internal/database"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("usage: gator login <username>")
	}

	username := cmd.args[0]

	ctx := context.Background()
	_, err := s.db.GetUser(ctx, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("user not found: %s", username)
		}
		return err
	}

	if err := s.cfg.SetUser(username); err != nil {
		return err
	}

	fmt.Println("user has been set")

	return nil
}

func handlerUsers(s *state, cmd command) error {
	ctx := context.Background()
	users, err := s.db.GetUsers(ctx)
	if err != nil {
		return err
	}
	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("usage: gator register <username>")
	}

	username := cmd.args[0]
	uid := uuid.New()
	created_at := time.Now()
	updated_at := time.Now()

	ctx := context.Background()
	user, err := s.db.CreateUser(ctx, database.CreateUserParams{ID: uid, CreatedAt: created_at, UpdatedAt: updated_at, Name: username})

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			return fmt.Errorf("user already exists: %s", username)
		}
		return err
	}

	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Println("user has been created")
	fmt.Printf("%+v\n", user)

	return nil
}

func handlerReset(s *state, cmd command) error {
	ctx := context.Background()
	return s.db.ResetTable(ctx)
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("usage: gator agg <time_between_reqs>")
	}

	ctx := context.Background()
	time_between_reqs, _ := time.ParseDuration(cmd.args[0])
	ticker := time.NewTicker(time_between_reqs)

	for ; ; <-ticker.C {
		scrapeFeeds(ctx, s)
	}
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("usage: gator addfeed <name> <url>")
	}

	ctx := context.Background()
	name := cmd.args[0]
	url := cmd.args[1]
	created_at := time.Now()
	updated_at := time.Now()

	uid := uuid.New()
	feed, err := s.db.CreateFeed(ctx, database.CreateFeedParams{ID: uid, Name: name, Url: url, UserID: user.ID, CreatedAt: created_at, UpdatedAt: updated_at})
	if err != nil {
		return err
	}

	_, err = s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{ID: uid, UserID: user.ID, CreatedAt: created_at, UpdatedAt: updated_at, FeedID: feed.ID})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			return fmt.Errorf("already following feed: %s", feed.Name)
		}
		return fmt.Errorf("error following feed: %w", err)
	}

	fmt.Printf("%+v\n", feed)

	return nil

}

func handlerFeed(s *state, cmd command) error {
	ctx := context.Background()

	feeds, err := s.db.GetFeeds(ctx)
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Printf("%s - %s - %s\n", feed.Name, feed.Url, feed.UserName)
	}

	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("usage: gator follow <url>")
	}

	url := cmd.args[0]
	ctx := context.Background()
	uid := uuid.New()
	created_at := time.Now()
	updated_at := time.Now()

	feed, err := s.db.GetFeed(ctx, url)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("feed not found")
		}
		return fmt.Errorf("error fetching feed: %w", err)
	}

	follow, err := s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{ID: uid, UserID: user.ID, CreatedAt: created_at, UpdatedAt: updated_at, FeedID: feed.ID})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			return fmt.Errorf("already following feed: %s", feed.Name)
		}
		return fmt.Errorf("error following feed: %w", err)
	}

	fmt.Printf("%s followed %s\n", follow.UserName, follow.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	ctx := context.Background()

	follows, err := s.db.GetFeedFollowsForUser(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("error listing follows: %w", err)
	}

	for _, follow := range follows {
		fmt.Printf("%s - %s\n", follow.UserName, follow.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("usage: gator unfollow <url>")
	}

	ctx := context.Background()
	url := cmd.args[0]
	feed, err := s.db.GetFeed(ctx, url)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("feed not found")
		}
		return fmt.Errorf("error fetching feed: %w", err)
	}

	return s.db.DeleteFeedFollow(ctx, database.DeleteFeedFollowParams{UserID: user.ID, FeedID: feed.ID})
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.args) > 0 {
		if specifiedLimit, err := strconv.Atoi(cmd.args[0]); err == nil {
			limit = specifiedLimit
		} else {
			return fmt.Errorf("invalid limit: %w", err)
		}
	}

	ctx := context.Background()
	posts, err := s.db.GetPostsForUser(ctx, database.GetPostsForUserParams{Limit: int32(limit), UserID: user.ID})

	if err != nil {
		return err
	}

	fmt.Println(posts)

	return nil
}

