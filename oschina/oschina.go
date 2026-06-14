// Package oschina is the library behind the oschina command: the HTTP client,
// request shaping, and typed data models for OSChina (开源中国).
//
// The client GETs the public OSChina XML API at
// https://www.oschina.net/action/api/news_list. No authentication is required.
// It sets a real User-Agent, paces requests, and retries transient 429/5xx
// errors with exponential backoff.
package oschina

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to OSChina.
const DefaultUserAgent = "oschina/dev (+https://github.com/tamnd/oschina-cli)"

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://www.oschina.net",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the OSChina XML API.
type Client struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

// News fetches open-source news items from OSChina.
//
// newsType is "latest" or "top". page is 1-indexed. pageSize controls how many
// items per page (typically up to 20). limit truncates the result; 0 means no
// extra truncation beyond pageSize.
func (c *Client) News(ctx context.Context, newsType string, page, pageSize, limit int) ([]NewsItem, error) {
	url := fmt.Sprintf("%s/action/api/news_list?type=%s&p=%d&pageSize=%d",
		c.cfg.BaseURL, newsType, page, pageSize)

	raw, err := c.get(ctx, url)
	if err != nil {
		return nil, err
	}

	var resp oschinaResponse
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode news: %w", err)
	}

	items := resp.NewsList.Items
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}

	out := make([]NewsItem, 0, len(items))
	for i, w := range items {
		out = append(out, wireToNewsItem(w, i+1))
	}
	return out, nil
}

// get fetches a URL, retrying on transient errors.
func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.do(ctx, url)
		if err == nil {
			return b, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "application/xml, text/xml, */*")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
