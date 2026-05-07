package main

import (
	"context"
	"database/sql"
	"fmt"
	"gator/internal/database"
	"strings"
	"time"

	"github.com/google/uuid"
)

func scrapeFeeds(ctx context.Context, s *state) error {

	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		return fmt.Errorf("couldn't get feed: %w", err)
	}

	if err = s.db.MarkFeedFetched(ctx, feed.ID); err != nil {
		return fmt.Errorf("couldn't mark feed: %w", err)
	}

	resp, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		return fmt.Errorf("couldn't fetch feed: %w", err)
	}

	for c, item := range resp.Channel.Item {
		fmt.Printf("Title %d: %s\n", c+1, item.Title)
		pubdate, err := parsePubDate(item.PubDate)
		if err != nil {
			fmt.Printf("couldn't parse pubdate %q: %v\n", item.PubDate, err)
		}
		_, err = s.db.CreatePost(ctx, database.CreatePostParams{
			ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Title: item.Title,
			Url: item.Link, Description: item.Description, PublishedAt: sql.NullTime{Time: pubdate, Valid: err == nil}, FeedID: feed.ID,
		})

		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
		}
			
	}

	return nil
}

func parsePubDate(pubDate string) (time.Time, error) {
	t, err := time.Parse(time.RFC1123Z, pubDate)
	if err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("couldn't parse pubdate: %q", pubDate)
}
