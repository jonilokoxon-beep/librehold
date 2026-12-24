package game_test

import (
	"testing"

	"librehold/internal/game"
	"librehold/internal/game/gametest"
)

func TestStoreClaimAndBuy(t *testing.T) {
	w, v := gametest.NewTestWorld(1)
	me := game.PlayerID(v.OwnerID)
	v.Resources = game.Resources{}
	if err := game.BuyOffer(w, me, v.ID, "supply_crate"); err == nil {
		t.Fatal("bought without crowns")
	}
	if err := game.ClaimTestCrowns(w, me); err != nil {
		t.Fatal(err)
	}
	if err := game.ClaimTestCrowns(w, me); err == nil {
		t.Fatal("claimed twice in a day")
	}
	if err := game.BuyOffer(w, me, v.ID, "nothing"); err == nil {
		t.Fatal("bought an unknown offer")
	}
	if err := game.BuyOffer(w, me, v.ID, "builders_rush"); err == nil {
		t.Fatal("rushed an empty queue")
	}
	if err := game.BuyOffer(w, me, v.ID, "supply_crate"); err != nil {
		t.Fatal(err)
	}
	st := w.Human(me).Store
	offer := game.StoreOffers["supply_crate"]
	if st.Crowns != game.TestCrownsPerDay-offer.Crowns || len(st.Purchases) != 1 {
		t.Fatalf("%+v", st)
	}
	if v.Resources.Wood != min(offer.Resources, game.VillageStorageCapacity(v)) {
		t.Fatalf("got %+v", v.Resources)
	}
	// Nothing is charged for a crate that would not fit at all.
	full := game.VillageStorageCapacity(v)
	v.Resources = game.Resources{Wood: full, Clay: full, Iron: full}
	before := st.Crowns
	if err := game.BuyOffer(w, me, v.ID, "supply_crate"); err == nil || w.Human(me).Store.Crowns != before {
		t.Fatalf("charged for nothing: %v", err)
	}
}

func TestBuildersRush(t *testing.T) {
	w, v := gametest.NewTestWorld(1)
	me := game.PlayerID(v.OwnerID)
	v.Resources = game.Resources{Wood: 1000, Clay: 1000, Iron: 1000}
	if _, err := game.EnqueueBuild(w, me, v.ID, game.BMain); err != nil {
		t.Fatal(err)
	}
	if err := game.ClaimTestCrowns(w, me); err != nil {
		t.Fatal(err)
	}
	before := v.BuildQueue[0].CompletesAt
	if err := game.BuyOffer(w, me, v.ID, "builders_rush"); err != nil {
		t.Fatal(err)
	}
	want := before - (before-w.Now())/4
	if got := v.BuildQueue[0].CompletesAt; got != want {
		t.Fatalf("completes %d, want %d", got, want)
	}
	if at, ok := w.ScheduledAt("build:" + v.ID); !ok || at != want {
		t.Fatalf("event %d %v", at, ok)
	}
}
