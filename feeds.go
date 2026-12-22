package main

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"

	"github.com/alexlangev/rss-aggregator/internal/database"
)

// fetch feed from provided url, return feed struct
func fetchFeed(ctx context.Context, feedURL string) (*database.RSSFeed, error) {
	req, err := http.NewRequestWithContext(context.Background(), "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")

	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	var data database.RSSFeed
	if xml.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	// cleanup channel
	data.Channel.Title = html.UnescapeString(data.Channel.Link)
	data.Channel.Description = html.UnescapeString(data.Channel.Description)

	// cleanup each channel item
	for _, item := range data.Channel.Item {
		item.Title = html.UnescapeString(item.Title)
		item.Description = html.UnescapeString(item.Description)
	}

	return &data, nil
}
