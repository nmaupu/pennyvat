package model

const (
	PrefixDeductibleABS  = "44566"
	PrefixDeductibleImmo = "44562"
	PrefixCollected      = "44571009" // TVA collectée à 20%
)

func GetAllPrefixes() []string {
	return []string{
		PrefixDeductibleABS,
		PrefixDeductibleImmo,
		PrefixCollected,
	}
}
