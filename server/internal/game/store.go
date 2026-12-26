package game

import "slices"

// The store is a test mode: crowns are handed out for free and no money exists anywhere. A server offers it only
// when its host switches it on. Selling crowns would need a payment provider and artwork that allows it.

const (
	// TestCrownsPerDay is what a player can claim once in 24 hours.
	TestCrownsPerDay = 200
	storeClaimEvery  = 24 * 60 * MsPerMinute
	storeKeep        = 20 // purchases remembered per player
	// FirstPurchaseBonus is added of each resource with the first offer a player buys.
	FirstPurchaseBonus = 500.0
)

type StoreOffer struct {
	Crowns int `json:"crowns"`
	// Resources adds this much of each resource, up to the storehouse.
	Resources float64 `json:"resources,omitempty"`
	// BuildCut takes this share off what remains of the construction in progress.
	BuildCut float64 `json:"buildCut,omitempty"`
	// Once means a player can buy it only one time in a world.
	Once bool `json:"once,omitempty"`
}

var StoreOfferOrder = []string{"starter_pack", "supply_crate", "builders_rush"}

var StoreOffers = map[string]StoreOffer{
	"starter_pack":  {Crowns: 50, Resources: 3000, Once: true},
	"supply_crate":  {Crowns: 100, Resources: 2000},
	"builders_rush": {Crowns: 60, BuildCut: 0.25},
}

type Purchase struct {
	Offer  string `json:"offer"`
	Crowns int    `json:"crowns"`
	At     int64  `json:"at"`
}

// StoreState is one player's crowns in one world.
type StoreState struct {
	Crowns    int        `json:"crowns"`
	Spent     int        `json:"spent,omitempty"` // lifetime, for the VIP level
	ClaimedAt *int64     `json:"claimedAt,omitempty"`
	Owned     []string   `json:"owned,omitempty"` // one-time offers bought
	BonusUsed bool       `json:"bonusUsed,omitempty"`
	Purchases []Purchase `json:"purchases,omitempty"`
}

// ClaimTestCrowns gives the daily test crowns.
func ClaimTestCrowns(w World, actor PlayerID) error {
	h := w.Human(actor)
	if h == nil {
		return Rule("invalid", nil)
	}
	now := w.Now()
	var next StoreState
	if h.Store != nil {
		next = *h.Store
	}
	if next.ClaimedAt != nil && now-*next.ClaimedAt < storeClaimEvery {
		return Rule("storeClaimed", nil)
	}
	next.Crowns += TestCrownsPerDay
	next.ClaimedAt = &now
	h.Store = &next
	return nil
}

// BuyOffer spends crowns on an offer for one of the player's villages. Nothing is charged unless it has an effect.
func BuyOffer(w World, actor PlayerID, villageID, offerID string) error {
	v, err := ownsVillage(w, actor, villageID, "store-buy")
	if err != nil {
		return err
	}
	h := w.Human(actor)
	offer, ok := StoreOffers[offerID]
	if h == nil || !ok {
		return Rule("invalid", nil)
	}
	if offer.Once && h.Store != nil && slices.Contains(h.Store.Owned, offerID) {
		return Rule("storeOnce", nil)
	}
	price := VIPPrice(h.Store, offer.Crowns)
	if h.Store == nil || h.Store.Crowns < price {
		return Rule("storeCrowns", nil)
	}
	Touch(w, v)
	switch {
	case offer.Resources > 0:
		if !addResources(v, offer.Resources) {
			return Rule("storeFull", nil)
		}
	case offer.BuildCut > 0:
		if len(v.BuildQueue) == 0 || v.BuildQueue[0].CompletesAt <= w.Now() {
			return Rule("helpNothing", nil)
		}
		head := &v.BuildQueue[0]
		head.CompletesAt -= int64(float64(head.CompletesAt-w.Now()) * offer.BuildCut)
		RescheduleBuildQueue(v, w.Now(), w.Config())
		ScheduleBuildHead(w, v)
	}
	if err := spendCrowns(w, h, offerID, price); err != nil {
		return err
	}
	// spendCrowns left h with its own copy of the store.
	if offer.Once {
		h.Store.Owned = append(slices.Clone(h.Store.Owned), offerID)
	}
	if !h.Store.BonusUsed {
		h.Store.BonusUsed = true
		addResources(v, FirstPurchaseBonus) // lost if the storehouse is already full
	}
	return nil
}

// addResources puts the same amount of each resource into a village, up to the storehouse; false if none fits.
func addResources(v *Village, amount float64) bool {
	full := VillageStorageCapacity(v)
	if v.Resources.Wood >= full && v.Resources.Clay >= full && v.Resources.Iron >= full {
		return false
	}
	add := func(have float64) float64 { return max(have, min(full, have+amount)) }
	v.Resources = Resources{add(v.Resources.Wood), add(v.Resources.Clay), add(v.Resources.Iron)}
	return true
}

func spendCrowns(w World, h *HumanState, what string, price int) error {
	if h.Store == nil || h.Store.Crowns < price {
		return Rule("storeCrowns", nil)
	}
	next := *h.Store
	next.Crowns -= price
	next.Spent += price
	all := append(append([]Purchase{}, next.Purchases...), Purchase{Offer: what, Crowns: price, At: w.Now()})
	next.Purchases = all[max(0, len(all)-storeKeep):]
	h.Store = &next
	return nil
}
