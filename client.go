package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Client struct {
	url    string
	client *http.Client
}

type SearchParams struct {
	Query      string
	Categories string
	Engines    string
	Language   string
	PageNo     int
	TimeRange  string
	SafeSearch int
	Limit      int
}

type SearchResponse struct {
	Query       string   `json:"query"`
	Results     []Result `json:"results"`
	Answers     []string `json:"answers,omitempty"`
	Suggestions []string `json:"suggestions,omitempty"`
	Corrections []string `json:"corrections,omitempty"`
}

type Result struct {
	URL       string   `json:"url"`
	Title     string   `json:"title"`
	Content   string   `json:"content"`
	Engines   []string `json:"engines"`
	Score     float64  `json:"score"`
	Published string   `json:"published,omitempty"`
}

type Engine struct {
	Name       string   `json:"name"`
	Categories []string `json:"categories"`
	Enabled    bool     `json:"enabled"`
}

func NewClient() (*Client, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	return &Client{
		url:    cfg.URL,
		client: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (c *Client) Search(p SearchParams) (*SearchResponse, error) {
	q := url.Values{}
	q.Set("q", p.Query)
	q.Set("format", "json")
	if p.Categories != "" {
		q.Set("categories", p.Categories)
	}
	if p.Engines != "" {
		q.Set("engines", p.Engines)
	}
	if p.Language != "" {
		q.Set("language", p.Language)
	}
	if p.PageNo > 1 {
		q.Set("pageno", strconv.Itoa(p.PageNo))
	}
	if p.TimeRange != "" {
		q.Set("time_range", p.TimeRange)
	}
	if p.SafeSearch > 0 {
		q.Set("safesearch", strconv.Itoa(p.SafeSearch))
	}

	resp, err := c.client.Get(c.url + "/search?" + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("SearXNG returned HTTP %d", resp.StatusCode)
	}

	var raw struct {
		Query   string `json:"query"`
		Results []struct {
			URL           string   `json:"url"`
			Title         string   `json:"title"`
			Content       string   `json:"content"`
			Engines       []string `json:"engines"`
			Score         float64  `json:"score"`
			PublishedDate *string  `json:"publishedDate"`
		} `json:"results"`
		Answers     []any    `json:"answers"`
		Suggestions []string `json:"suggestions"`
		Corrections []string `json:"corrections"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	sr := &SearchResponse{
		Query: raw.Query,
	}

	limit := len(raw.Results)
	if p.Limit > 0 && p.Limit < limit {
		limit = p.Limit
	}

	for _, r := range raw.Results[:limit] {
		result := Result{
			URL:     r.URL,
			Title:   r.Title,
			Content: r.Content,
			Engines: r.Engines,
			Score:   r.Score,
		}
		if r.PublishedDate != nil && *r.PublishedDate != "" {
			result.Published = *r.PublishedDate
		}
		sr.Results = append(sr.Results, result)
	}

	// Answers can be strings or objects with an "answer" field
	for _, a := range raw.Answers {
		switch v := a.(type) {
		case string:
			sr.Answers = append(sr.Answers, v)
		case map[string]any:
			if ans, ok := v["answer"].(string); ok {
				sr.Answers = append(sr.Answers, ans)
			}
		}
	}

	if len(raw.Suggestions) > 0 {
		sr.Suggestions = raw.Suggestions
	}
	if len(raw.Corrections) > 0 {
		sr.Corrections = raw.Corrections
	}

	return sr, nil
}

func (c *Client) Engines() ([]Engine, error) {
	resp, err := c.client.Get(c.url + "/config")
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	var raw struct {
		Engines []struct {
			Name       string   `json:"name"`
			Categories []string `json:"categories"`
			Enabled    bool     `json:"enabled"`
		} `json:"engines"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	var engines []Engine
	for _, e := range raw.Engines {
		engines = append(engines, Engine{
			Name:       e.Name,
			Categories: e.Categories,
			Enabled:    e.Enabled,
		})
	}
	return engines, nil
}

func (c *Client) Categories() ([]string, error) {
	resp, err := c.client.Get(c.url + "/config")
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	var raw struct {
		Categories []string `json:"categories"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return raw.Categories, nil
}
