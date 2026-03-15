package api

import (
	"context"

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

func (l *ledgerEntryClient) Get(ctx context.Context, id int64) (*model.LedgerEntry, error) {
	entry := &model.LedgerEntry{}
	if err := l.client.get(ctx, "/ledger_entries", id, entry); err != nil {
		return nil, err
	}

	return entry, nil
}
