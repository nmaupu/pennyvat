package model

const (
	PrefixDeductibleABS  = "44566"
	PrefixDeductibleImmo = "44562"
	PrefixCollected      = "44571009" // TVA collectée à 20%
	PrefixClients        = "411"      // Comptes clients - pour calculer la BASE_HT
	PrefixServicesSell   = "706"      // Prestations de services
	PrefixBaseHT         = "99999999" // Non existent prefix to store base HT
)

func GetAllPrefixes() []string {
	return []string{
		PrefixDeductibleABS,
		PrefixDeductibleImmo,
		PrefixCollected,
		PrefixClients,
		PrefixServicesSell,
		PrefixBaseHT,
	}
}
