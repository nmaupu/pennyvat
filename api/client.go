package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/nmaupu/pennyvat/cfg"
	"github.com/nmaupu/pennyvat/model"
	"github.com/rs/zerolog"
)

type client struct {
	BaseURL       string
	APIKey        string
	Client        *http.Client
	Logger        *zerolog.Logger
	mu            sync.Mutex
	rateLimitUntil time.Time
}

func NewClient(config *cfg.PennyvatConfig, logger *zerolog.Logger) *client {
	if config == nil {
		return nil
	}

	return &client{
		BaseURL: config.Pennylane.APIURL,
		APIKey:  config.Pennylane.APIKey,
		Client:  http.DefaultClient,
		Logger:  logger,
	}
}

func (c *client) newRequestWithContext(ctx context.Context, method, endpoint string, body io.Reader, filter []model.FilterEntry, extraQuery map[string]string) (*http.Request, error) {
	var filterBytes []byte
	var err error
	if filter != nil {
		filterBytes, err = json.Marshal(filter)
		if err != nil {
			return nil, err
		}
	}

	u, err := url.Parse(c.BaseURL + endpoint)
	if err != nil {
		return nil, err
	}

	q := u.Query()
	if len(filterBytes) > 0 {
		q.Set("filter", string(filterBytes))
	}
	for k, v := range extraQuery {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	return req, nil
}

// doWithRateLimit runs one HTTP round-trip via doRequest. On 429 it waits for
// Retry-After then retries the same request. All calls are serialized so no
// other request runs until the current one (and its retries) complete.
func (c *client) doWithRateLimit(ctx context.Context, doRequest func() (*http.Response, []byte, error)) (statusCode int, body []byte, err error) {
	for {
		c.mu.Lock()
		now := time.Now()
		if now.Before(c.rateLimitUntil) {
			wait := time.Until(c.rateLimitUntil)
			c.mu.Unlock()
			select {
			case <-ctx.Done():
				return 0, nil, ctx.Err()
			case <-time.After(wait):
			}
			continue
		}
		resp, body, err := doRequest()
		if err != nil {
			c.mu.Unlock()
			return 0, nil, err
		}
		if resp.StatusCode != 429 {
			c.mu.Unlock()
			return resp.StatusCode, body, nil
		}
		retryAfter := 2
		if s := resp.Header.Get("Retry-After"); s != "" {
			if n, parseErr := strconv.Atoi(s); parseErr == nil && n > 0 {
				retryAfter = n
			}
		}
		c.rateLimitUntil = time.Now().Add(time.Duration(retryAfter) * time.Second)
		c.Logger.Info().
			Int("retry_after_seconds", retryAfter).
			Time("retry_at", c.rateLimitUntil).
			Msg("Rate limited by Pennylane API (429), waiting before retry")
		// Hold lock during sleep so no other request runs until we retry
		select {
		case <-ctx.Done():
			c.mu.Unlock()
			return 0, nil, ctx.Err()
		case <-time.After(time.Duration(retryAfter) * time.Second):
		}
		c.mu.Unlock()
	}
}

func (c *client) listPage(ctx context.Context, endpoint string, filter []model.FilterEntry, cursor string, response any) error {
	extraQuery := make(map[string]string)
	if cursor != "" {
		extraQuery["cursor"] = cursor
	}

	statusCode, body, err := c.doWithRateLimit(ctx, func() (*http.Response, []byte, error) {
		req, err := c.newRequestWithContext(ctx, http.MethodGet, endpoint, nil, filter, extraQuery)
		if err != nil {
			return nil, nil, err
		}
		resp, err := c.Client.Do(req)
		if err != nil {
			return nil, nil, err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, nil, err
		}
		return resp, body, nil
	})
	if err != nil {
		return err
	}

	if statusCode < 200 || statusCode >= 300 {
		return fmt.Errorf("pennylane returned status %d: %s", statusCode, string(body))
	}

	return json.Unmarshal(body, response)
}

func (c *client) get(ctx context.Context, endpoint string, id int64, response any) error {
	c.Logger.Trace().
		Str("endpoint", endpoint).
		Int64("id", id).
		Msg("Getting id")

	statusCode, body, err := c.doWithRateLimit(ctx, func() (*http.Response, []byte, error) {
		req, err := c.newRequestWithContext(ctx,
			http.MethodGet,
			filepath.Join(endpoint, strconv.FormatInt(id, 10)),
			nil, nil, nil)
		if err != nil {
			return nil, nil, err
		}
		resp, err := c.Client.Do(req)
		if err != nil {
			return nil, nil, err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, nil, err
		}
		return resp, body, nil
	})
	if err != nil {
		return err
	}

	if statusCode < 200 || statusCode >= 300 {
		return fmt.Errorf("pennylane returned status %d: %s", statusCode, string(body))
	}

	return json.Unmarshal(body, response)
}
