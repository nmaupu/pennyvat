package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/nmaupu/pennyvat/cfg"
	"github.com/nmaupu/pennyvat/model"
	"github.com/rs/zerolog"
)

var _ Clients = (*clients)(nil)

type Clients interface {
	GetLedgerAccountsClient() LedgerAccountsClient
	GetLedgerEntryLinesClient() LedgerEntryLinesClient
	GetLedgerEntryClient() LedgerEntryClient
}

type client struct {
	baseURL        string
	apiKey         string
	httpClient     *http.Client
	logger         *zerolog.Logger
	mu             sync.Mutex
	rateLimitUntil time.Time
}

type clients struct {
	c *client

	accounts     LedgerAccountsClient
	accountsOnce sync.Once

	entryLines     LedgerEntryLinesClient
	entryLinesOnce sync.Once

	entries     LedgerEntryClient
	entriesOnce sync.Once
}

func NewClients(config *cfg.PennyvatConfig, logger *zerolog.Logger) Clients {
	return &clients{
		c: &client{
			baseURL:    config.Pennylane.APIURL,
			apiKey:     config.Pennylane.APIKey,
			httpClient: http.DefaultClient,
			logger:     logger,
		},
	}
}

func (cl *clients) GetLedgerAccountsClient() LedgerAccountsClient {
	cl.accountsOnce.Do(func() {
		cl.accounts = &ledgerAccountsClient{cl.c}
	})
	return cl.accounts
}

func (cl *clients) GetLedgerEntryLinesClient() LedgerEntryLinesClient {
	cl.entryLinesOnce.Do(func() {
		cl.entryLines = &ledgerEntryLinesClient{cl.c}
	})
	return cl.entryLines
}

func (cl *clients) GetLedgerEntryClient() LedgerEntryClient {
	cl.entriesOnce.Do(func() {
		cl.entries = &ledgerEntryClient{cl.c}
	})
	return cl.entries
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

	u, err := url.Parse(c.baseURL + endpoint)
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

	req.Header.Set("X-Use-2026-API-Changes", "true")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	return req, nil
}

// doWithRateLimit runs one HTTP round-trip via doRequest. On 429 it waits for
// Retry-After then retries the same request. Concurrent calls are serialized
// through the mutex, and rateLimitUntil prevents any request while rate-limited.
func (c *client) doWithRateLimit(ctx context.Context, doRequest func() (*http.Response, []byte, error)) (int, []byte, error) {
	for {
		statusCode, body, err, retryAfter := c.execRequest(doRequest)
		if retryAfter <= 0 {
			return statusCode, body, err
		}
		select {
		case <-ctx.Done():
			return 0, nil, ctx.Err()
		case <-time.After(retryAfter):
		}
	}
}

// execRequest runs a single attempt under the mutex. A positive retryAfter
// means the caller should wait and retry; statusCode/body/err are only
// meaningful when retryAfter is 0.
func (c *client) execRequest(doRequest func() (*http.Response, []byte, error)) (statusCode int, body []byte, err error, retryAfter time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if wait := time.Until(c.rateLimitUntil); wait > 0 {
		return 0, nil, nil, wait
	}

	resp, body, err := doRequest()
	if err != nil {
		return 0, nil, err, 0
	}

	if resp.StatusCode != 429 {
		return resp.StatusCode, body, nil, 0
	}

	retrySeconds := 2
	if s := resp.Header.Get("Retry-After"); s != "" {
		if n, parseErr := strconv.Atoi(s); parseErr == nil && n > 0 {
			retrySeconds = n
		}
	}
	d := time.Duration(retrySeconds) * time.Second
	c.rateLimitUntil = time.Now().Add(d)
	c.logger.Info().
		Int("retry_after_seconds", retrySeconds).
		Time("retry_at", c.rateLimitUntil).
		Msg("Rate limited by Pennylane API (429), waiting before retry")

	return 0, nil, nil, d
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
		resp, err := c.httpClient.Do(req)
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

func (c *client) get(ctx context.Context, endpoint string, response any, includeMigrationHeader bool) error {
	c.logger.Trace().
		Str("endpoint", endpoint).
		Msg("Getting id")

	statusCode, body, err := c.doWithRateLimit(ctx, func() (*http.Response, []byte, error) {
		req, err := c.newRequestWithContext(ctx, http.MethodGet, endpoint, nil, nil, nil)
		if err != nil {
			return nil, nil, err
		}

		// Ensuring req does not contain the buggy header (new pagination) because some IDs are truncated in the response otherwise
		if !includeMigrationHeader {
			req.Header.Set("X-Use-2026-API-Changes", "false")
		}

		resp, err := c.httpClient.Do(req)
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
