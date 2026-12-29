package vat

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/nmaupu/pennyvat/api"
	"github.com/nmaupu/pennyvat/model"
	"github.com/rs/zerolog"
	"github.com/shopspring/decimal"
)

type mockAccountLister struct {
	results map[string][]model.LedgerAccount
	err     error
}

func (m *mockAccountLister) ListLedgerAccountsByPrefix(_ context.Context, prefix string) ([]model.LedgerAccount, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.results[prefix], nil
}

type mockEntryLinesLister struct {
	items []model.LedgerEntryLine
	err   error
}

func (m *mockEntryLinesLister) ListLedgerEntryLines(_ context.Context, _, _ int, _ []model.LedgerAccount) ([]model.LedgerEntryLine, error) {
	return m.items, m.err
}

func (*mockEntryLinesLister) GetLetteredByID(context.Context, int64) ([]model.LedgerEntryLine, error) {
	return nil, errors.New("unexpected GetLetteredByID call")
}

func (*mockEntryLinesLister) GetLetteredByURL(context.Context, string) ([]model.LedgerEntryLine, error) {
	return nil, errors.New("unexpected GetLetteredByURL call")
}

func (*mockEntryLinesLister) Get(context.Context, int64) (*model.LedgerEntryLine, error) {
	return nil, errors.New("unexpected ledger entry line Get call")
}

type mockEntryGetter struct {
	entries map[int64]*model.LedgerEntry
	calls   int
}

func (m *mockEntryGetter) Get(_ context.Context, id int64) (*model.LedgerEntry, error) {
	m.calls++
	entry, ok := m.entries[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return entry, nil
}

type mockClients struct {
	accounts   api.LedgerAccountsClient
	entryLines api.LedgerEntryLinesClient
	entries    api.LedgerEntryClient
}

func (m mockClients) GetLedgerAccountsClient() api.LedgerAccountsClient     { return m.accounts }
func (m mockClients) GetLedgerEntryLinesClient() api.LedgerEntryLinesClient { return m.entryLines }
func (m mockClients) GetLedgerEntryClient() api.LedgerEntryClient           { return m.entries }

func newTestService(accounts *mockAccountLister, lines *mockEntryLinesLister, entries *mockEntryGetter) Service {
	logger := zerolog.New(io.Discard)
	return Newservice(mockClients{accounts: accounts, entryLines: lines, entries: entries}, &logger)
}

func TestComputeAmount(t *testing.T) {
	tests := []struct {
		name    string
		debit   string
		credit  string
		want    string
		wantErr bool
	}{
		{name: "debit only", debit: "100.50", credit: "0", want: "-100.50"},
		{name: "credit only", debit: "0", credit: "200.75", want: "200.75"},
		{name: "both non-zero uses debit", debit: "50.00", credit: "30.00", want: "-50.00"},
		{name: "both zero", debit: "0", credit: "0", want: "0"},
		{name: "high precision", debit: "0", credit: "1234.5678", want: "1234.5678"},
		{name: "invalid debit", debit: "abc", credit: "0", wantErr: true},
		{name: "invalid credit", debit: "0", credit: "xyz", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := computeAmount(tt.debit, tt.credit)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := decimal.RequireFromString(tt.want)
			if !got.Equal(want) {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}

func TestComputeVAT(t *testing.T) {
	accounts := &mockAccountLister{
		results: map[string][]model.LedgerAccount{
			"4457": {{ID: 1, Number: "44571", Label: "TVA collectée"}},
		},
	}

	lines := &mockEntryLinesLister{
		items: []model.LedgerEntryLine{
			{
				ID:            10,
				Debit:         "100.00",
				Credit:        "0",
				LedgerAccount: model.LedgerAccountRef{ID: 1, Number: "44571"},
				LedgerEntry:   model.LedgerEntryRef{ID: 100},
			},
			{
				ID:            11,
				Debit:         "0",
				Credit:        "50.25",
				LedgerAccount: model.LedgerAccountRef{ID: 1, Number: "44571"},
				LedgerEntry:   model.LedgerEntryRef{ID: 100},
			},
		},
	}

	entries := &mockEntryGetter{
		entries: map[int64]*model.LedgerEntry{
			100: {ID: 100, Label: "Facture client"},
		},
	}

	svc := newTestService(accounts, lines, entries)
	result, err := svc.ComputeVAT(context.Background(), 2025, 3, []string{"4457"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(result))
	}

	want0 := decimal.RequireFromString("-100.00")
	if !result[0].Amount.Equal(want0) {
		t.Errorf("line 0: got %s, want %s", result[0].Amount, want0)
	}
	if result[0].Label != "Facture client" {
		t.Errorf("line 0: got label %q, want %q", result[0].Label, "Facture client")
	}

	want1 := decimal.RequireFromString("50.25")
	if !result[1].Amount.Equal(want1) {
		t.Errorf("line 1: got %s, want %s", result[1].Amount, want1)
	}
}

func TestComputeVAT_EntryCacheDeduplicates(t *testing.T) {
	accounts := &mockAccountLister{
		results: map[string][]model.LedgerAccount{
			"4457": {{ID: 1, Number: "44571"}},
		},
	}

	lines := &mockEntryLinesLister{
		items: []model.LedgerEntryLine{
			{ID: 10, Debit: "10", Credit: "0", LedgerAccount: model.LedgerAccountRef{Number: "44571"}, LedgerEntry: model.LedgerEntryRef{ID: 100}},
			{ID: 11, Debit: "20", Credit: "0", LedgerAccount: model.LedgerAccountRef{Number: "44571"}, LedgerEntry: model.LedgerEntryRef{ID: 100}},
			{ID: 12, Debit: "30", Credit: "0", LedgerAccount: model.LedgerAccountRef{Number: "44571"}, LedgerEntry: model.LedgerEntryRef{ID: 200}},
		},
	}

	entries := &mockEntryGetter{
		entries: map[int64]*model.LedgerEntry{
			100: {ID: 100, Label: "Entry A"},
			200: {ID: 200, Label: "Entry B"},
		},
	}

	svc := newTestService(accounts, lines, entries)
	result, err := svc.ComputeVAT(context.Background(), 2025, 3, []string{"4457"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(result))
	}

	// entry 100 referenced twice but should only be fetched once
	if entries.calls != 2 {
		t.Errorf("expected 2 API calls (cached), got %d", entries.calls)
	}
}

func TestLineString(t *testing.T) {
	line := Line{
		Amount:        decimal.NewFromFloat(123.4),
		AccountNumber: "44571",
		AccountID:     42,
		Label:         "Test facture",
		Date:          "2025-03-15",
	}
	want := "2025-03-15 Test facture - 123.40 (44571) - accountID=42"
	if got := line.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
