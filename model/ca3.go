package model

import (
	"fmt"
	"slices"
	"strings"

	"github.com/shopspring/decimal"
)

type Field struct {
	Name  string `mapstructure:"name"`
	Label string `mapstructure:"label"`
}

type CA3 map[Field]decimal.Decimal

var (
	CA3Mapping = map[string][]Field{
		PrefixCollected:      {fieldVATCollected},
		PrefixDeductibleABS:  {fieldDeduc},
		PrefixDeductibleImmo: {fieldDeducImmo},
		PrefixBaseHT:         {fieldServiceSell, fieldBaseHT}, // The base HT is stored from the 411 clients with multiple API requests
		PrefixServicesSell:   {},                              // ignoring those lines
		PrefixClients:        {},                              // ignoring those lines
	}
)

var (
	fieldServiceSell = Field{
		Name:  "A1",
		Label: "Ventes, prestations de services",
	}
	fieldBaseHT = Field{
		Name:  "8",
		Label: "Taux normal 20%",
	}
	fieldDeducImmo = Field{
		Name:  "19",
		Label: "Biens constituant des immobilisations",
	}
	fieldDeduc = Field{
		Name:  "20",
		Label: "Autres biens et services",
	}
	fieldReport = Field{
		Name:  "22 (not implemented - check!)",
		Label: "Report du crédit apparaissant ligne 27 de la précédente déclaration",
	}
	fieldVATCollected = Field{
		Name:  "VAT collected",
		Label: "VAT collected",
	}
)

func NewCA3() CA3 {
	return map[Field]decimal.Decimal{
		fieldServiceSell: decimal.Zero,
		fieldBaseHT:      decimal.Zero,
		fieldDeducImmo:   decimal.Zero,
		fieldReport:      decimal.Zero,
	}
}

func (ca3 CA3) Add(accountNumber string, amount decimal.Decimal) error {
	// Looking for account number prefix given the entire accountNumber
	prefix := ""
	for _, p := range GetAllPrefixes() {
		if strings.HasPrefix(accountNumber, p) {
			prefix = p
			break
		}
	}

	if prefix == "" {
		return nil // ignoring
	}

	fields, ok := CA3Mapping[prefix]
	if !ok {
		return fmt.Errorf("unknown prefix %s for CA3", prefix)
	}

	for _, field := range fields {
		ca3[field] = ca3[field].Add(amount)
	}

	return nil
}

func (ca3 CA3) Get(f Field) decimal.Decimal {
	v, ok := ca3[f]
	if !ok {
		return decimal.Zero
	}
	return v
}

func (ca3 CA3) String() string {
	ret := []string{}
	collected := ca3.Get(fieldVATCollected).Abs()
	deduc := ca3.Get(fieldDeduc).Abs()
	deducImmo := ca3.Get(fieldDeducImmo).Abs()
	report := ca3.Get(fieldReport).Abs()

	toPay := collected.Sub(deduc.Add(deducImmo).Add(report)).Round(0)
	if toPay.IsNegative() {
		ca3[fieldReport].Add(toPay)
		toPay = decimal.Zero
	}

	keys := []Field{}
	for k := range ca3 {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b Field) int {
		return -1 * strings.Compare(a.Name, b.Name)
	})

	for _, key := range keys {
		v := ca3[key]
		ret = append(ret, fmt.Sprintf("%s: %s", key.Name, v.Abs().Round(0).String()))
	}
	ret = append(ret, fmt.Sprintf("To pay: %s", toPay.Abs()))

	return strings.Join(ret, "\n")
}
