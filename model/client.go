package model

import (
	"fmt"
	"net/http"
)

type Client struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

func (c *Client) ListLedgerEntryLines(rawFilter string) (*LedgerEntryLinesResponse, error) {
	return nil, fmt.Errorf("Not implemented")
}
