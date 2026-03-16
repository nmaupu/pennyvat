package api

import (
	"context"
	"fmt"

	"github.com/nmaupu/pennyvat/model"
)

const (
	ledgerEntryEndpoint = "/ledger_entries"
)

type LedgerEntryClient interface {
	Get(ctx context.Context, id int64) (*model.LedgerEntry, error)
}

type ledgerEntryClient struct {
	*client
}

func (l *ledgerEntryClient) Get(ctx context.Context, id int64) (*model.LedgerEntry, error) {
	entry := &model.LedgerEntry{}
	if err := l.get(ctx, fmt.Sprintf("%s/%d", ledgerEntryEndpoint, id), entry, true); err != nil {
		return nil, err
	}

	return entry, nil
}
