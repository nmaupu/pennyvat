package model

import (
	"time"

	"github.com/samber/lo"
)

var _ PennylaneResponder[LedgerEntryLine] = (*LedgerEntryLinesResponse)(nil)

type LedgerEntryLinesResponse struct {
	PennylaneResponse[LedgerEntryLine]
	TotalPages  int `json:"total_pages"`
	CurrentPage int `json:"current_page"`
	PerPage     int `json:"per_page"`
	TotalItems  int `json:"total_items"`
}

func (l *LedgerEntryLinesResponse) GetItems() []LedgerEntryLine {
	return l.Items
}

func (l *LedgerEntryLinesResponse) GetHasMore() bool {
	return lo.FromPtr(l.HasMore)
}

func (l *LedgerEntryLinesResponse) GetNextCursor() string {
	return lo.FromPtr(l.NextCursor)
}

type LedgerEntryLine struct {
	ID        int64     `json:"id"`
	Label     string    `json:"label"`
	Debit     string    `json:"debit"`
	Credit    string    `json:"credit"`
	Date      string    `json:"date"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Journal JournalRef `json:"journal"`

	Categories []Category `json:"categories"`

	LedgerAccount LedgerAccountRef `json:"ledger_account"`
	LedgerEntry   LedgerEntryRef   `json:"ledger_entry"`

	LetteredLedgerEntryLines LetteredLedgerEntryLines `json:"lettered_ledger_entry_lines"`
}

type JournalRef struct {
	ID  int64  `json:"id"`
	URL string `json:"url"`
}

type LedgerAccountRef struct {
	ID     int64  `json:"id"`
	Number string `json:"number"`
	URL    string `json:"url"`
}

type LedgerEntryRef struct {
	ID int64 `json:"id"`
}

type LetteredLedgerEntryLines struct {
	IDs []int64 `json:"ids"`
	URL string  `json:"url"`
}

type Category struct {
	ID             int64             `json:"id"`
	Label          string            `json:"label"`
	Weight         string            `json:"weight"`
	CategoryGroup  *CategoryGroupRef `json:"category_group,omitempty"`
	AnalyticalCode string            `json:"analytical_code"`
	CreatedAt      *time.Time        `json:"created_at,omitempty"`
	UpdatedAt      *time.Time        `json:"updated_at,omitempty"`
}

type CategoryGroupRef struct {
	ID int64 `json:"id"`
}
