package game

import "slices"

// The season lasts as long as the world. Village points move it forward, so it is earned by playing. Each tier gives
// every resource to one village: on the free track, and again on the premium track of whoever holds the pass.

type SeasonTier struct {
	Points  int     `json:"points"`
	Free    float64 `json:"free"`
	Premium float64 `json:"premium"`
}

var SeasonTiers = []SeasonTier{
	{60, 200, 300}, {150, 300, 450}, {350, 500, 750}, {700, 800, 1200},
	{1500, 1200, 1800}, {3000, 2000, 3000}, {6000, 3000, 4500}, {10000, 5000, 7500},
}

// SeasonPassCrowns is the price of the premium track, in the test store.
const SeasonPassCrowns = 300

type SeasonState struct {
	Premium        bool  `json:"premium,omitempty"`
	ClaimedFree    []int `json:"claimedFree,omitempty"`
	ClaimedPremium []int `json:"claimedPremium,omitempty"`
}

// VIP levels come from crowns spent and only make the store cheaper.
var (
	VIPSpend    = []int{300, 800, 2000}
	VIPDiscount = []int{5, 10, 15} // percent
)

func VIPLevel(s *StoreState) int {
	level := 0
	for _, need := range VIPSpend {
		if s != nil && s.Spent >= need {
			level++
		}
	}
	return level
}

// VIPPrice is what an offer costs this player.
func VIPPrice(s *StoreState, price int) int {
	if level := VIPLevel(s); level > 0 {
		return price - price*VIPDiscount[level-1]/100
	}
	return price
}

// BuySeasonPass opens the premium track.
func BuySeasonPass(w World, actor PlayerID) error {
	h := w.Human(actor)
	if h == nil {
		return Rule("invalid", nil)
	}
	if h.Season != nil && h.Season.Premium {
		return Rule("seasonOwned", nil)
	}
	if err := spendCrowns(w, h, "season_pass", SeasonPassCrowns); err != nil {
		return err
	}
	var next SeasonState
	if h.Season != nil {
		next = *h.Season
	}
	next.Premium = true
	h.Season = &next
	return nil
}

// ClaimSeasonReward gives one reached tier's resources, once per track. Nothing is used up if none would fit.
func ClaimSeasonReward(w World, actor PlayerID, villageID string, tier int, premium bool) error {
	v, err := ownsVillage(w, actor, villageID, "claim-season")
	if err != nil {
		return err
	}
	h, p := w.Human(actor), w.Player(actor)
	if h == nil || p == nil || tier < 0 || tier >= len(SeasonTiers) {
		return Rule("invalid", nil)
	}
	var next SeasonState
	if h.Season != nil {
		next = *h.Season
	}
	claimed, amount := &next.ClaimedFree, SeasonTiers[tier].Free
	if premium {
		if !next.Premium {
			return Rule("seasonLocked", nil)
		}
		claimed, amount = &next.ClaimedPremium, SeasonTiers[tier].Premium
	}
	if p.Points < SeasonTiers[tier].Points {
		return Rule("seasonNotReached", map[string]any{"points": SeasonTiers[tier].Points})
	}
	if slices.Contains(*claimed, tier) {
		return Rule("seasonClaimed", nil)
	}
	Touch(w, v)
	if !addResources(v, amount) {
		return Rule("storeFull", nil)
	}
	*claimed = append(slices.Clone(*claimed), tier)
	h.Season = &next
	return nil
}
