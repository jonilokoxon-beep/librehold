package game_test

import (
	"math"
	"testing"

	"librehold/internal/game"
	"librehold/internal/game/gametest"
)

func TestCivilizationPerks(t *testing.T) {
	join := func(c game.CivilizationID) (*gametest.MemWorld, *game.Village) {
		w, _ := gametest.NewTestWorld(1)
		v, err := game.JoinHumanWithCivilization(w, "h9", "Ada", 9, game.QuadrantRandom, c)
		if err != nil {
			t.Fatal(err)
		}
		v.Bonus = nil
		return w, v
	}
	// The same village with no civilization is the yardstick.
	plain := func(v *game.Village) *game.Village {
		c := *v
		c.Civilization = ""
		return &c
	}

	for _, civ := range game.Civilizations {
		w, v := join(civ.ID)
		cfg := w.Config()
		if v.Civilization != civ.ID {
			t.Fatalf("%s: village carries %q", civ.ID, v.Civilization)
		}
		ratio := func(f func(*game.Village) float64) float64 { return f(v) / f(plain(v)) }
		got := [3]float64{
			ratio(func(v *game.Village) float64 { return game.VillageProductionPerHour(v, game.Wood, cfg) }),
			ratio(func(v *game.Village) float64 { return float64(game.RecruitTimeMs(game.USpear, 1, cfg, v)) }),
			ratio(func(v *game.Village) float64 { return float64(game.CheckBuild(w, v, game.BMain).DurationMs) }),
		}
		want := map[game.CivilizationID][3]float64{
			game.CivilizationVerdant:  {1.05, 1, 1},
			game.CivilizationAurelian: {1, 0.95, 1},
			game.CivilizationIronclad: {1, 1, 0.95},
		}[civ.ID]
		for i := range got {
			if math.Abs(got[i]-want[i]) > 0.001 {
				t.Errorf("%s: production, recruit, build ratios %v, want %v", civ.ID, got, want)
				break
			}
		}
	}
}

func TestCivilizationFollowsTheOwner(t *testing.T) {
	w, _ := gametest.NewTestWorld(1)
	v, err := game.JoinHumanWithCivilization(w, "h9", "Ada", 9, game.QuadrantRandom, game.CivilizationVerdant)
	if err != nil {
		t.Fatal(err)
	}
	game.SetOwner(w, v, "")
	if v.Civilization != "" {
		t.Fatalf("an abandoned village keeps %q", v.Civilization)
	}
}
