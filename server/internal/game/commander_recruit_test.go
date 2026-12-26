package game_test

import (
	"testing"

	"librehold/internal/game"
	"librehold/internal/game/gametest"
)

func TestRecruitCommander(t *testing.T) {
	w, v := gametest.NewTestWorld(1)
	me := game.PlayerID(v.OwnerID)
	refused := func(id, village, why string) {
		t.Helper()
		if err := game.RecruitCommander(w, me, village, id); err == nil {
			t.Fatalf("%s: recruited", why)
		}
	}
	v.Buildings[game.BStable], v.Buildings[game.BStorage] = 0, 20
	v.Resources = game.Resources{Wood: 5000, Clay: 5000, Iron: 5000}
	refused("lyra", v.ID, "no stable")
	v.Buildings[game.BStable] = 3
	refused("nobody", v.ID, "unknown commander")
	refused("aurelius", v.ID, "already owned")
	refused("lyra", "v:0:0", "someone else's village")
	v.Resources = game.Resources{Wood: 10}
	refused("lyra", v.ID, "cannot pay")

	v.Resources = game.Resources{Wood: 5000, Clay: 5000, Iron: 5000}
	if err := game.RecruitCommander(w, me, v.ID, "lyra"); err != nil {
		t.Fatal(err)
	}
	if v.Resources != (game.Resources{Wood: 3000, Clay: 3500, Iron: 3500}) {
		t.Fatalf("paid wrong: %+v", v.Resources)
	}
	if got := game.FindCommander(w.Human(me), "lyra"); got == nil || got.Level != 1 {
		t.Fatalf("not in the roster: %+v", got)
	}
	refused("lyra", v.ID, "twice")
}

func TestEveryCommanderSkillDoesSomething(t *testing.T) {
	for _, def := range game.CommanderCatalog {
		for i := range game.CommanderSkillCount {
			p := &game.CommanderProgress{ID: def.ID}
			p.SkillLevels[i] = 1
			if game.CommanderBonusesOf(p) == (game.CommanderBonuses{}) {
				t.Errorf("%s skill %d has no effect", def.ID, i+1)
			}
		}
	}
}
