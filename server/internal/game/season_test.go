package game_test

import (
	"testing"

	"librehold/internal/game"
	"librehold/internal/game/gametest"
)

func TestSeasonPass(t *testing.T) {
	w, v := gametest.NewTestWorld(1)
	me := game.PlayerID(v.OwnerID)
	v.Resources = game.Resources{}
	first := game.SeasonTiers[0]
	w.Player(me).Points = first.Points - 1
	if err := game.ClaimSeasonReward(w, me, v.ID, 0, false); err == nil {
		t.Fatal("claimed an unreached tier")
	}
	w.Player(me).Points = first.Points
	if err := game.ClaimSeasonReward(w, me, v.ID, 0, true); err == nil {
		t.Fatal("claimed the premium track without the pass")
	}
	if err := game.ClaimSeasonReward(w, me, v.ID, 0, false); err != nil {
		t.Fatal(err)
	}
	if v.Resources.Wood != first.Free {
		t.Fatalf("got %+v", v.Resources)
	}
	if err := game.ClaimSeasonReward(w, me, v.ID, 0, false); err == nil {
		t.Fatal("claimed twice")
	}
	for _, bad := range []int{-1, len(game.SeasonTiers)} {
		if err := game.ClaimSeasonReward(w, me, v.ID, bad, false); err == nil {
			t.Fatal("unknown tier")
		}
	}

	if err := game.BuySeasonPass(w, me); err == nil {
		t.Fatal("bought without crowns")
	}
	w.Human(me).Store = &game.StoreState{Crowns: 1000}
	if err := game.BuySeasonPass(w, me); err != nil {
		t.Fatal(err)
	}
	if err := game.BuySeasonPass(w, me); err == nil {
		t.Fatal("bought twice")
	}
	v.Resources = game.Resources{}
	if err := game.ClaimSeasonReward(w, me, v.ID, 0, true); err != nil {
		t.Fatal(err)
	}
	if v.Resources.Wood != first.Premium {
		t.Fatalf("got %+v", v.Resources)
	}
}

func TestVIPDiscountsWhatWasSpent(t *testing.T) {
	for spent, want := range map[int]int{0: 0, 299: 0, 300: 1, 800: 2, 2000: 3, 99999: 3} {
		if got := game.VIPLevel(&game.StoreState{Spent: spent}); got != want {
			t.Errorf("spent %d: level %d", spent, got)
		}
	}
	if got := game.VIPPrice(&game.StoreState{Spent: 800}, 100); got != 90 {
		t.Errorf("price %d", got)
	}
}
