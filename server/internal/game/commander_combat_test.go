package game

import (
	"math"
	"testing"
)

func TestCommanderBattleBonuses(t *testing.T) {
	progress := &CommanderProgress{ID: "aurelius", SkillLevels: [CommanderSkillCount]int{3, 2, 5, 5}}
	got := CommanderBonusesOf(progress)
	for name, pair := range map[string][2]float64{
		"attack": {got.Attack, 0.06}, "losses": {got.Losses, 0.02}, "carry": {got.Carry, 0.10}, "xp": {got.XP, 0.25},
	} {
		if math.Abs(pair[0]-pair[1]) > 1e-9 {
			t.Errorf("%s = %v, want %v", name, pair[0], pair[1])
		}
	}
	if CommanderBonusesOf(nil) != (CommanderBonuses{}) {
		t.Fatal("nil commander must preserve baseline")
	}
}

func TestCommanderCarryRaisesTheHaul(t *testing.T) {
	in := battleInput(battleOpts{attacker: UnitCounts{UAxe: 100}})
	base := ResolveBattle(in)
	in.CommanderCarryBonus = 0.1
	if got := ResolveBattle(in); math.Abs(got.HaulCapacity-base.HaulCapacity*1.1) > 1e-9 {
		t.Fatalf("capacity %v, want %v", got.HaulCapacity, base.HaulCapacity*1.1)
	}
}

func TestCommanderModifiersAreBoundedInBattleResolver(t *testing.T) {
	in := battleInput(battleOpts{attacker: UnitCounts{UAxe: 100}, defender: UnitCounts{USpear: 20}})
	base := ResolveBattle(in)
	in.CommanderAttackBonus = 1
	in.CommanderLossReduction = 1
	boosted := ResolveBattle(in)
	if math.Abs(boosted.AttackPower-base.AttackPower*1.15) > 1e-9 {
		t.Fatalf("attack modifier was not capped: base=%v boosted=%v", base.AttackPower, boosted.AttackPower)
	}
	if boosted.AttackerLosses.Total() > base.AttackerLosses.Total() {
		t.Fatalf("loss doctrine increased losses: base=%d boosted=%d", base.AttackerLosses.Total(), boosted.AttackerLosses.Total())
	}
}
