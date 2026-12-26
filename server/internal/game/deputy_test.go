package game_test

import (
	"math"
	"testing"

	"librehold/internal/game"
	"librehold/internal/game/gametest"
)

func TestDeputyCommander(t *testing.T) {
	w, v := gametest.NewTestWorld(1)
	me := game.PlayerID(v.OwnerID)
	h := w.Human(me)
	if err := game.SetDeputyCommander(h, "lyra"); err == nil {
		t.Fatal("appointed a commander not owned")
	}
	if err := game.SetDeputyCommander(h, "aurelius"); err == nil {
		t.Fatal("the leader cannot also be the deputy")
	}
	h.Commanders = append(h.Commanders, game.CommanderProgress{ID: "lyra", Level: 1})
	if err := game.SetDeputyCommander(h, "lyra"); err != nil {
		t.Fatal(err)
	}
	// Making the deputy the leader empties the deputy's post.
	if err := game.SetActiveCommander(h, "lyra"); err != nil || h.DeputyCommanderID != "" {
		t.Fatalf("%v %q", err, h.DeputyCommanderID)
	}
	if err := game.SetDeputyCommander(h, "aurelius"); err != nil {
		t.Fatal(err)
	}
	if err := game.SetDeputyCommander(h, ""); err != nil || h.DeputyCommanderID != "" {
		t.Fatal("cannot dismiss the deputy")
	}
}

func TestDeputyAddsHalfOfTheSkills(t *testing.T) {
	lead := &game.CommanderProgress{ID: "aurelius", SkillLevels: [game.CommanderSkillCount]int{2}}
	second := &game.CommanderProgress{ID: "darius", SkillLevels: [game.CommanderSkillCount]int{4},
		Equipment: game.Equipment{Weapon: "iron_blade"}}
	got := game.ArmyBonuses(lead, second)
	// 2 levels of 2% from the leader, half of 4 levels of 2% from the deputy, whose equipment stays at home.
	if math.Abs(got.Attack-0.08) > 1e-9 {
		t.Fatalf("attack %v", got.Attack)
	}
	if game.ArmyBonuses(nil, second) != (game.CommanderBonuses{}) {
		t.Fatal("a deputy without a leader adds nothing")
	}
}
