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

	"github.com/nmaupu/pennyvat/cfg"
	"github.com/nmaupu/pennyvat/model"
	"github.com/rs/zerolog"
)

type client struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
	Logger  *zerolog.Logger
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

func (c *client) listPage(ctx context.Context, endpoint string, filter []model.FilterEntry, cursor string, response any) error {
	extraQuery := make(map[string]string)
	if cursor != "" {
		extraQuery["cursor"] = cursor
	}

	req, err := c.newRequestWithContext(ctx, http.MethodGet, endpoint, nil, filter, extraQuery)
	if err != nil {
		return err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("pennylane returned status %d: %s", resp.StatusCode, string(body))
	}

	return json.Unmarshal(body, response)
}

func (c *client) get(ctx context.Context, endpoint string, id int64, response any) error {
	req, err := c.newRequestWithContext(ctx,
		http.MethodGet,
		filepath.Join(endpoint, strconv.FormatInt(id, 10)),
		nil, nil, nil)
	if err != nil {
		return err
	}

	c.Logger.Trace().
		Str("url", req.URL.String()).
		Str("query", req.URL.RawQuery).
		Msg("Getting id")

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("pennylane returned status %d: %s", resp.StatusCode, string(body))
	}

	return json.Unmarshal(body, response)
}
