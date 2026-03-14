package model

import "time"

type LedgerEntry struct {
	ID            int64     `json:"id"`
	Label         string    `json:"label"`
	PieceNumber   string    `json:"piece_number"`
	Date          string    `json:"date"`
	DueDate       *string   `json:"due_date"`
	InvoiceNumber string    `json:"invoice_number"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Journal    JournalRef `json:"journal"`
	Categories []Category `json:"categories"`

	Attachment *Attachment `json:"attachment"`

	LedgerEntryLines []LedgerEntryLine `json:"ledger_entry_lines"`
}

type Attachment struct {
	Filename string `json:"filename"`
	URL      string `json:"url"`
}
