package game

// CivilizationID is an original kingdom identity. IDs are stable save/API values.
type CivilizationID string

const (
	CivilizationAurelian CivilizationID = "aurelian"
	CivilizationVerdant  CivilizationID = "verdant"
	CivilizationIronclad CivilizationID = "ironclad"
	DefaultCivilization  CivilizationID = CivilizationAurelian
)

// Civilization is server-authored identity data. Gameplay modifiers are deliberately not
// exposed until their effects are implemented and covered by balance tests.
type Civilization struct {
	ID           CivilizationID `json:"id"`
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	Architecture string         `json:"architecture"`
	Doctrine     string         `json:"doctrine"`
}

// Civilizations is the canonical catalogue; clients must treat it as read-only presentation data.
var Civilizations = [...]Civilization{
	{ID: CivilizationAurelian, Name: "Aurelian Dominion", Description: "A disciplined realm built around fortified capitals and balanced armies.", Architecture: "Sunlit limestone, bronze roofs and monumental courtyards.", Doctrine: "Order and balanced development"},
	{ID: CivilizationVerdant, Name: "Verdant Concord", Description: "A federation of river kingdoms, fertile valleys and thriving trade roads.", Architecture: "Green-glazed roofs, timber halls and terraced gardens.", Doctrine: "Agriculture and commerce"},
	{ID: CivilizationIronclad, Name: "Ironclad Pact", Description: "A coalition of mountain strongholds and master builders.", Architecture: "Dark stone keeps, ironwork bridges and forge-lit halls.", Doctrine: "Fortification and industry"},
}

// CivilizationByID returns a copy of the matching server-authored civilization.
func CivilizationByID(id CivilizationID) (Civilization, bool) {
	for _, civilization := range Civilizations {
		if civilization.ID == id {
			return civilization, true
		}
	}
	return Civilization{}, false
}

// CivilizationForPlayer safely resolves old saves and missing values to the original default.
func CivilizationForPlayer(p *Player) Civilization {
	if p != nil {
		if civilization, ok := CivilizationByID(p.Civilization); ok {
			return civilization
		}
	}
	civilization, _ := CivilizationByID(DefaultCivilization)
	return civilization
}
