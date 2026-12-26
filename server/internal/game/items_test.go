package game_test

import (
	"testing"

	"librehold/internal/game"
	"librehold/internal/game/gametest"
)

func TestForgeItem(t *testing.T) {
	w, v := gametest.NewTestWorld(1)
	me := game.PlayerID(v.OwnerID)
	refused := func(item, village, why string) {
		t.Helper()
		if err := game.ForgeItem(w, me, village, item); err == nil {
			t.Fatalf("%s: forged", why)
		}
	}
	v.Buildings[game.BStorage] = 20
	v.Buildings[game.BSmithy] = 0
	v.Resources = game.Resources{Wood: 5000, Clay: 5000, Iron: 5000}
	refused("iron_blade", v.ID, "no smithy")
	v.Buildings[game.BSmithy] = 1
	refused("nothing", v.ID, "unknown item")
	refused("iron_blade", "v:0:0", "someone else's village")
	v.Resources = game.Resources{Wood: 1}
	refused("iron_blade", v.ID, "cannot pay")

	v.Resources = game.Resources{Wood: 5000, Clay: 5000, Iron: 5000}
	if err := game.ForgeItem(w, me, v.ID, "iron_blade"); err != nil {
		t.Fatal(err)
	}
	cost := game.ItemRules["iron_blade"].Cost
	if v.Resources.Iron != 5000-cost.Iron {
		t.Fatalf("paid wrong: %+v", v.Resources)
	}
	refused("iron_blade", v.ID, "twice")
}

func TestEquipItemMovesBetweenCommanders(t *testing.T) {
	h := &game.HumanState{Commanders: game.StartingCommanders(), Items: []string{"iron_blade"}}
	h.Commanders = append(h.Commanders, game.CommanderProgress{ID: "lyra", Level: 1})
	if err := game.EquipItem(h, "aurelius", game.SlotArmor, "iron_blade"); err == nil {
		t.Fatal("a weapon went into the armour slot")
	}
	if err := game.EquipItem(h, "aurelius", game.SlotWeapon, "dawn_blade"); err == nil {
		t.Fatal("equipped an item that was never forged")
	}
	if err := game.EquipItem(h, "darius", game.SlotWeapon, "iron_blade"); err == nil {
		t.Fatal("equipped a commander who is not recruited")
	}
	if err := game.EquipItem(h, "aurelius", "boots", ""); err == nil {
		t.Fatal("unknown slot accepted")
	}
	for _, id := range []string{"aurelius", "lyra"} {
		if err := game.EquipItem(h, id, game.SlotWeapon, "iron_blade"); err != nil {
			t.Fatal(err)
		}
	}
	a, l := game.FindCommander(h, "aurelius"), game.FindCommander(h, "lyra")
	if a.Equipment.Weapon != "" || l.Equipment.Weapon != "iron_blade" {
		t.Fatalf("one item on two commanders: %+v %+v", a.Equipment, l.Equipment)
	}
	if got := game.CommanderBonusesOf(l).Attack; got != game.ItemRules["iron_blade"].Value {
		t.Fatalf("attack %v", got)
	}
	if err := game.EquipItem(h, "lyra", game.SlotWeapon, ""); err != nil {
		t.Fatal(err)
	}
	if l.Equipment.Weapon != "" {
		t.Fatal("not unequipped")
	}
}

// The combat caps must leave room for the best skills and equipment together.
func TestBestLoadoutStaysUnderTheCombatCaps(t *testing.T) {
	for _, def := range game.CommanderCatalog {
		h := &game.HumanState{Commanders: []game.CommanderProgress{{ID: def.ID}}, Items: game.ItemOrder}
		for i := range game.CommanderSkillCount {
			h.Commanders[0].SkillLevels[i] = game.CommanderMaxSkillLevel
		}
		for _, item := range game.ItemOrder {
			slot := game.ItemRules[item].Slot
			best := h.Commanders[0]
			if err := game.EquipItem(h, def.ID, slot, item); err != nil {
				t.Fatal(err)
			}
			b := game.CommanderBonusesOf(&h.Commanders[0])
			if b.Attack > game.MaxCommanderAttack || b.Losses > game.MaxCommanderLosses || b.Carry > game.MaxCommanderCarry {
				t.Errorf("%s with %s (was %+v): %+v is over a cap", def.ID, item, best.Equipment, b)
			}
		}
	}
}
