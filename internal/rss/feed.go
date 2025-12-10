package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"os"
)

func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	req.Header.Set("User-Agent", "gatorT")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	var rssf RSSFeed
	decoder := xml.NewDecoder(resp.Body)

	decoder.Decode(&rssf)

	return &rssf, nil
}
