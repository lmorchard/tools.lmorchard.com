package linkding

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Bookmark is the subset of a Linkding bookmark this project cares about.
type Bookmark struct {
	ID          int      `json:"id"`
	URL         string   `json:"url"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Notes       string   `json:"notes"`
	TagNames    []string `json:"tag_names"`
	DateAdded   string   `json:"date_added"`
	DateMod     string   `json:"date_modified"`
	IsArchived  bool     `json:"is_archived"`
}

type resp struct {
	Count    int        `json:"count"`
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []Bookmark `json:"results"`
}

// Client is a minimal read-only Linkding API client.
type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		BaseURL: baseURL,
		Token:   token,
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
}

// ListTagged returns every bookmark carrying tag, following pagination.
func (c *Client) ListTagged(tag string) ([]Bookmark, error) {
	var all []Bookmark
	q := url.Values{}
	q.Set("q", "!"+tag)
	q.Set("limit", "100")
	next := c.BaseURL + "/api/bookmarks/?" + q.Encode()

	for next != "" {
		var page resp
		if err := c.get(next, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Results...)
		next = page.Next
	}
	return all, nil
}

func (c *Client) get(u string, out any) error {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Token "+c.Token)
	req.Header.Set("Accept", "application/json")

	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("linkding %s: %s: %s", u, res.Status, string(body))
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// ParseDate accepts the timestamp shapes Linkding emits.
func ParseDate(s string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05.999999Z07:00", "2006-01-02T15:04:05Z"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
