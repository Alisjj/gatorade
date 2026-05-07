package main

import (
	"context"
	"fmt"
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
	}

	return nil
}
