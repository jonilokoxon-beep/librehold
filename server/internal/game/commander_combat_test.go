package game

import (
	"math"
	"testing"
)

func TestCommanderBattleBonuses(t *testing.T) {
	progress := &CommanderProgress{SkillLevels: [CommanderSkillCount]int{3, 2, 5, 5}}
	attack, losses := CommanderBattleBonuses(progress)
	if math.Abs(attack-0.06) > 1e-9 || math.Abs(losses-0.02) > 1e-9 {
		t.Fatalf("unexpected doctrine bonuses: attack=%v losses=%v", attack, losses)
	}
	attack, losses = CommanderBattleBonuses(nil)
	if attack != 0 || losses != 0 {
		t.Fatalf("nil commander must preserve baseline: %v %v", attack, losses)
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
