package game_test

import (
	"testing"

	"librehold/internal/game"
	"librehold/internal/game/gametest"
)

func TestGatherFromADeposit(t *testing.T) {
	w, v := gametest.NewTestWorld(1)
	me := game.PlayerID(v.OwnerID)
	v.Units[game.UAxe] = 500
	v.Resources = game.Resources{}
	deposits := game.DepositsOf(w, me, v)
	if len(deposits) != game.DepositCount {
		t.Fatalf("got %d deposits", len(deposits))
	}
	d := deposits[0]
	var army game.UnitCounts
	army[game.UAxe] = 100
	var none, tooMany game.UnitCounts
	tooMany[game.UAxe] = 501
	for _, bad := range []struct {
		i int
		u game.UnitCounts
	}{{0, none}, {0, tooMany}, {-1, army}, {game.DepositCount, army}} {
		if err := game.Gather(w, me, v.ID, bad.i, bad.u); err == nil {
			t.Fatalf("gathered with %+v", bad)
		}
	}
	if err := game.Gather(w, me, v.ID, 0, army); err != nil {
		t.Fatal(err)
	}
	if v.Units[game.UAxe] != 400 {
		t.Fatalf("units at home: %d", v.Units[game.UAxe])
	}
	if !game.DepositsOf(w, me, v)[0].Taken {
		t.Fatal("the deposit is still free")
	}
	if err := game.Gather(w, me, v.ID, 0, army); err == nil {
		t.Fatal("gathered the same deposit twice")
	}
	cmds := w.CommandsHome(v.ID)
	if len(cmds) != 1 || !cmds[0].Gather || cmds[0].Type != "return" {
		t.Fatalf("%+v", cmds)
	}
	want := min(d.Amount, 100*game.UnitDefs[game.UAxe].Haul)
	gametest.Advance(w, cmds[0].ArrivesAt-w.Now())
	if v.Units[game.UAxe] != 500 {
		t.Fatalf("the army did not come home: %d", v.Units[game.UAxe])
	}
	got := v.Resources.Wood + v.Resources.Clay + v.Resources.Iron
	// Production while away comes on top of the load.
	if got < want {
		t.Fatalf("brought %v, want at least %v", got, want)
	}
}

func TestDepositsChangeWithTheRound(t *testing.T) {
	w, v := gametest.NewTestWorld(1)
	me := game.PlayerID(v.OwnerID)
	v.Units[game.UAxe] = 10
	before := game.DepositsOf(w, me, v)
	var army game.UnitCounts
	army[game.UAxe] = 1
	if err := game.Gather(w, me, v.ID, 1, army); err != nil {
		t.Fatal(err)
	}
	gametest.Advance(w, before[1].EndsAt-w.Now())
	after := game.DepositsOf(w, me, v)
	if after[1].Taken || after[0].EndsAt <= before[0].EndsAt {
		t.Fatalf("%+v", after)
	}
	for _, d := range after {
		if d.X < 0 || d.Y < 0 || d.X >= w.Config().MapSize || d.Y >= w.Config().MapSize || (d.X == v.X && d.Y == v.Y) {
			t.Fatalf("deposit off the map: %+v", d)
		}
	}
}
