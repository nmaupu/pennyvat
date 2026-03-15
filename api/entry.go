package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/nmaupu/pennyvat/model"
)

type ledgerEntryClient struct {
	*client
}

func (c *client) NewLedgerEntryClient() *ledgerEntryClient {
	return &ledgerEntryClient{
		client: c,
	}
}

func (c *ledgerEntryClient) Get(ctx context.Context, id int64) (*model.LedgerEntry, error) {
	req, err := c.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("/ledger_entries/%d", id), nil, nil, nil)
	if err != nil {
		return nil, err
	}

	c.Logger.Trace().
		Str("url", req.URL.String()).
		Str("query", req.URL.RawQuery).
		Msg("Getting Ledger Entry")

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	c.Logger.Trace().
		Int("status", resp.StatusCode).
		Str("body", string(body)).
		Msg("Pennylane response")

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("pennylane returned status %d: %s", resp.StatusCode, string(body))
	}

	var result model.LedgerEntry
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
