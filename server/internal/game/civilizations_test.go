package game_test

import (
	"testing"

	"librehold/internal/game"
)

func TestCivilizationCatalogHasStableUniqueIDs(t *testing.T) {
	seen := map[game.CivilizationID]bool{}
	for _, civilization := range game.Civilizations {
		if civilization.ID == "" || civilization.Name == "" || civilization.Description == "" || civilization.Architecture == "" {
			t.Fatalf("incomplete civilization: %+v", civilization)
		}
		if seen[civilization.ID] {
			t.Fatalf("duplicate civilization id %q", civilization.ID)
		}
		seen[civilization.ID] = true
	}
	if len(seen) < 3 {
		t.Fatalf("expected at least three original civilizations, got %d", len(seen))
	}
}

func TestCivilizationForPlayerSupportsLegacySaves(t *testing.T) {
	got := game.CivilizationForPlayer(&game.Player{})
	if got.ID != game.DefaultCivilization {
		t.Fatalf("legacy player resolved to %q, want %q", got.ID, game.DefaultCivilization)
	}
	got = game.CivilizationForPlayer(&game.Player{Civilization: game.CivilizationVerdant})
	if got.ID != game.CivilizationVerdant {
		t.Fatalf("saved civilization resolved to %q", got.ID)
	}
}
