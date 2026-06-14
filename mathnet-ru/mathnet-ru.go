// Package mathnetru is the library behind the mathnet-ru CLI.
package mathnetru

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

// Config holds all tunables for a Client.
type Config struct {
	BaseURL   string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
	UserAgent string
}

// DefaultConfig returns production-ready defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://mathnet.ru",
		Rate:      300 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
		UserAgent: "mathnet-ru/dev (+https://github.com/tamnd/mathnet-ru-cli)",
	}
}

// Client talks to mathnet.ru.
type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

// NewClient builds a Client from cfg.
func NewClient(cfg Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

var (
	articleLinkRe = regexp.MustCompile(`href="(/(?:eng|rus)/([a-z]+)(\d+))"[^>]*>([^<]+)<`)
)

// Articles returns articles from the given journal issue.
func (c *Client) Articles(ctx context.Context, journal string, year, volume, issue int) ([]*Article, error) {
	url := fmt.Sprintf("%s/php/archive.phtml?jrnid=%s&wshow=issue&series=0&year=%d&volume=%d&issue=%d&option_lang=eng",
		c.cfg.BaseURL, journal, year, volume, issue)
	body, err := c.get(ctx, url)
	if err != nil {
		return nil, err
	}

	// mathnet.ru uses windows-1251
	decoded, _, err := transform.Bytes(charmap.Windows1251.NewDecoder(), body)
	if err != nil {
		// fallback to raw
		decoded = body
	}

	return parseArticles(string(decoded), journal, year, volume, issue, c.cfg.BaseURL), nil
}

func parseArticles(htmlStr, journal string, year, volume, issue int, baseURL string) []*Article {
	matches := articleLinkRe.FindAllStringSubmatch(htmlStr, -1)
	seen := map[string]bool{}
	var out []*Article
	rank := 1
	for _, m := range matches {
		path := m[1]
		jrnID := m[2]
		artID := m[3]
		title := strings.Join(strings.Fields(html.UnescapeString(m[4])), " ")

		if jrnID != journal {
			continue
		}
		key := path
		if seen[key] || title == "" {
			continue
		}
		seen[key] = true

		out = append(out, &Article{
			Rank:    rank,
			ID:      artID,
			Journal: journal,
			Year:    year,
			Volume:  volume,
			Issue:   issue,
			Title:   title,
			URL:     baseURL + path,
		})
		rank++
	}
	return out
}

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
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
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

	resp, err := c.http.Do(req)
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

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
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
