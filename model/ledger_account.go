package model

import (
	"time"

	"github.com/samber/lo"
)

var _ PennylaneResponder[LedgerAccount] = (*LedgerAccountsResponse)(nil)

type LedgerAccountsResponse struct {
	PennylaneResponse[LedgerAccount]
	TotalPages  int `json:"total_pages"`
	CurrentPage int `json:"current_page"`
	PerPage     int `json:"per_page"`
	TotalItems  int `json:"total_items"`
}

func (l *LedgerAccountsResponse) GetItems() []LedgerAccount {
	return l.Items
}

func (l *LedgerAccountsResponse) GetHasMore() bool {
	return lo.FromPtr(l.HasMore)
}

func (l *LedgerAccountsResponse) GetNextCursor() string {
	return lo.FromPtr(l.NextCursor)
}

type LedgerAccount struct {
	ID         int64     `json:"id"`
	Number     string    `json:"number"`
	Label      string    `json:"label"`
	VATRate    string    `json:"vat_rate"`
	Country    string    `json:"country_alpha2"`
	Enabled    bool      `json:"enabled"`
	Type       string    `json:"type"`
	Letterable bool      `json:"letterable"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
