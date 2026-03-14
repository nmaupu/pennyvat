package model

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/rs/zerolog"
	"github.com/samber/lo"
)

type Client struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
	Logger  *zerolog.Logger
}

func (c *Client) NewRequest(method, endpoint string, body io.Reader, filter []FilterEntry, extraQuery map[string]string) (*http.Request, error) {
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

	req, err := http.NewRequest(method, u.String(), body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	return req, nil
}

func (c *Client) GetLedgerEntry(id int64) (*LedgerEntry, error) {
	req, err := c.NewRequest(http.MethodGet, fmt.Sprintf("/ledger_entries/%d", id), nil, nil, nil)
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

	var result LedgerEntry
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) ListPage(endpoint string, filter []FilterEntry, cursor string) ([]byte, error) {
	extraQuery := make(map[string]string)
	if cursor != "" {
		extraQuery["cursor"] = cursor
	}

	req, err := c.NewRequest(http.MethodGet, endpoint, nil, filter, extraQuery)
	if err != nil {
		return nil, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("pennylane returned status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func (c *Client) ListLedgerEntryLinesPage(filter []FilterEntry, cursor string) (*LedgerEntryLinesResponse, error) {
	b, err := c.ListPage("/ledger_entry_lines", filter, cursor)
	if err != nil {
		return nil, err
	}

	var result LedgerEntryLinesResponse
	if err := json.Unmarshal(b, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
func (c *Client) ListLedgerAccountsPage(filter []FilterEntry, cursor string) (*LedgerAccountsResponse, error) {
	b, err := c.ListPage("/ledger_accounts", filter, cursor)
	if err != nil {
		return nil, err
	}

	var result LedgerAccountsResponse
	if err := json.Unmarshal(b, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) ListLedgerEntryLines(year, month int, includeAccounts []LedgerAccount) ([]LedgerEntryLine, error) {
	firstDayOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	lastDayOfMonth := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC)
	accounts := []string{}
	for _, acc := range includeAccounts {
		accounts = append(accounts, acc.Number)
	}

	filter := []FilterEntry{
		{Field: "date", Operator: "gteq", Value: firstDayOfMonth.Format("2006-01-02")},
		{Field: "date", Operator: "lteq", Value: lastDayOfMonth.Format("2006-01-02")},
	}

	// This filter is limited so we prefer filtering in code directly
	// if len(accountsIDs) > 0 {
	// 	filter = append(filter, FilterEntry{Field: "ledger_account_id", Operator: "in", Value: string(accountsIDsJSON)})
	// }

	c.Logger.Debug().
		Int("num_accounts", len(accounts)).
		Strs("account_number", accounts).
		Msg("accounts filtered")

	listFunc := func(f []FilterEntry, cur string) (*LedgerEntryLinesResponse, error) {
		return c.ListLedgerEntryLinesPage(f, cur)
	}

	entryLines := []LedgerEntryLine{}
	it := NewIterator(c, filter, listFunc)
	for it.Next() {
		c.Logger.Debug().Str("func", "ListLedgerEntryLines").Msg("it.Next() is called")
		if it.Err() != nil {
			return nil, it.Err()
		}
		entryLines = append(entryLines, it.Items()...)
	}

	// Filter out included accounts
	return lo.Filter(entryLines, func(item LedgerEntryLine, index int) bool {
		return lo.Contains(accounts, item.LedgerAccount.Number)
	}), nil
}

func (c *Client) ListLedgerAccountsByPrefix(prefix string) ([]LedgerAccount, error) {
	filter := []FilterEntry{
		{
			Field:    "number",
			Operator: "start_with",
			Value:    prefix,
		},
	}

	listFunc := func(f []FilterEntry, cur string) (*LedgerAccountsResponse, error) {
		return c.ListLedgerAccountsPage(f, cur)
	}

	accounts := []LedgerAccount{}
	it := NewIterator(c, filter, listFunc)
	for it.Next() {
		c.Logger.Debug().Str("func", "ListLedgerAccountsByPrefix").Msg("it.Next() is called")
		if it.Err() != nil {
			return nil, it.Err()
		}
		accounts = append(accounts, it.Items()...)
	}

	return accounts, nil
}
