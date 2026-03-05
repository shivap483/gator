package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"

	"github.com/shivap483/gator/types"
)

func FetchFeed(ctx context.Context, feedURL string) (*types.RSSFeed, error) {
	requestWithContext, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	requestWithContext.Header.Set("User-Agent", "gator")
	httpClient := &http.Client{}
	resp, err := httpClient.Do(requestWithContext)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch feed: %s", resp.Status)
	}
	bytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	feed, err := ParseRSSFeed(bytes)
	if err != nil {
		return nil, err
	}
	return feed, nil
}

func ParseRSSFeed(data []byte) (*types.RSSFeed, error) {
	feed := types.RSSFeed{}
	err := xml.Unmarshal(data, &feed)
	if err != nil {
		return nil, err
	}
	html.UnescapeString(feed.Channel.Title)
	html.UnescapeString(feed.Channel.Description)
	for i := range feed.Channel.Items {
		html.UnescapeString(feed.Channel.Items[i].Title)
		html.UnescapeString(feed.Channel.Items[i].Description)
	}
	return &feed, nil
}
