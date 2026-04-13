package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Ondroidd/gator/internal/database"
	"github.com/Ondroidd/gator/rss"
	"github.com/google/uuid"
)

func handlerAggregate(s *state, cmd command) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("usage: %s <time_between_reqs>", cmd.Name)
	}

	durationString := cmd.Arguments[0]
	parsedDuration, err := time.ParseDuration(durationString)
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %v\n", parsedDuration)

	ticker := time.NewTicker(parsedDuration)
	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			log.Printf("error scraping feed: %v", err)
		}
	}

}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Arguments) != 2 {
		return fmt.Errorf("usage: %s <name> <url>", cmd.Name)
	}

	feedName := cmd.Arguments[0]
	url := cmd.Arguments[1]

	feedParams := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      feedName,
		Url:       url,
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		return fmt.Errorf("couldn't create new feed: %w", err)
	}

	fmt.Println("Feed created successfully:")
	printFeed(feed, user)
	fmt.Println()
	fmt.Println("=====================================")

	// follow the feed
	feedFollowParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	feedFollowRow, err := s.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return err
	}

	fmt.Printf("user %s now follows feed %s\n", s.config.CurrentUserName, feedFollowRow.FeedName)

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	if len(cmd.Arguments) != 0 {
		return fmt.Errorf("'%s' takes 0 arguments", cmd.Name)
	}

	feedsWithUserName, err := s.db.GetFeedsWithUsers(context.Background())
	if err != nil {
		return err
	}

	for idx, feed := range feedsWithUserName {
		fmt.Printf("%d. feed: %s, URL: %s, created by %s\n", idx+1, feed.Name, feed.Url, feed.UserName)
	}

	return nil
}

func handlerFollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("usage: %s <feed_url>", cmd.Name)
	}

	url := cmd.Arguments[0]

	// fetch the feed by URL
	feed, err := s.db.FetchFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("couldn't retrieve feed: %w", err)
	}

	feedFollowParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	feedFollowRow, err := s.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return err
	}

	fmt.Printf("user %s now follows feed %s\n", s.config.CurrentUserName, feedFollowRow.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.Arguments) != 0 {
		return fmt.Errorf("'%s' takes 0 arguments", cmd.Name)
	}

	// fetch current user's followed feeds
	followedFeeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("couldn't retrieve followed feeds from database: %w", err)
	}

	// print the feeds
	for idx, feed := range followedFeeds {
		fmt.Printf("%d. %s\n", idx+1, feed.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("usage: %s <feed_url>", cmd.Name)
	}

	url := cmd.Arguments[0]

	// fetch RSS feed by URL
	feed, err := s.db.FetchFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("couldn't retrieve feed: %w", err)
	}

	deleteFeedParams := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	// unfollow RSS feed
	err = s.db.DeleteFeedFollow(context.Background(), deleteFeedParams)
	if err != nil {
		return fmt.Errorf("couldn't unfollow feed: %w", err)
	}

	fmt.Printf("Feed '%v' successfully unfollowed.\n", feed.Name)

	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.Arguments) > 0 {
		parsed, err := strconv.Atoi(cmd.Arguments[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}
		limit = parsed
	}

	// fetch current user's posts
	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("couldn't retrieve posts from database: %w", err)
	}

	// print the posts
	fmt.Printf("Found %d posts for user %s:\n", len(posts), user.Name)
	for _, post := range posts {
		dateStr := "N/A"
		if post.PublishedAt.Valid {
			dateStr = post.PublishedAt.Time.Format("Mon Jan 2")
		}
		fmt.Printf("%s from %s\n", dateStr, post.Title)
		fmt.Printf("--- %s ---\n", post.Title)
		fmt.Printf("    %v\n", post.Description.String)
		fmt.Printf("Link: %s\n", post.Url)
		fmt.Println("=====================================")
	}

	return nil
}

func printFeed(feed database.Feed, user database.User) {
	fmt.Printf("* ID:            %s\n", feed.ID)
	fmt.Printf("* Created:       %v\n", feed.CreatedAt)
	fmt.Printf("* Updated:       %v\n", feed.UpdatedAt)
	fmt.Printf("* Name:          %s\n", feed.Name)
	fmt.Printf("* URL:           %s\n", feed.Url)
	fmt.Printf("* User:          %s\n", user.Name)
	if feed.LastFetchedAt.Valid {
		fmt.Printf("* LastFetchedAt: %v\n", feed.LastFetchedAt.Time)
	} else {
		fmt.Printf("* LastFetchedAt: N/A\n")
	}

}

func scrapeFeeds(s *state) error {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	_, err = s.db.MarkFeedFetched(context.Background(), nextFeed.ID)
	if err != nil {
		return err
	}

	fetchedFeed, err := rss.FetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		return err
	}

	for _, item := range fetchedFeed.Channel.Item {
		publishedAt := sql.NullTime{}
		formats := []string{time.RFC1123Z, time.RFC1123, time.RFC3339}
		for _, f := range formats {
			t, err := time.Parse(f, item.PubDate)
			if err == nil {
				publishedAt = sql.NullTime{Time: t, Valid: true}
				break
			}
		}
		_, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Title:       item.Title,
			Url:         item.Link,
			Description: sql.NullString{String: item.Description, Valid: item.Description != ""},
			PublishedAt: publishedAt,
			FeedID:      nextFeed.ID,
		})
		if err != nil {
			if strings.Contains(err.Error(), "duplicate") {
				continue
			}
			log.Printf("couldn't create post: %v", err)
			continue
		}

	}

	return nil
}
