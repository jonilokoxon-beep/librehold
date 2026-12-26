package game

// CommanderEffect is what a commander's skill improves. None of them changes travel time, so
// scheduled sends and announced arrivals stay exact.
type CommanderEffect string

const (
	EffectAttack CommanderEffect = "attack" // attack power
	EffectLosses CommanderEffect = "losses" // fewer losses in a won attack
	EffectCarry  CommanderEffect = "carry"  // haul capacity
	EffectXP     CommanderEffect = "xp"     // commander experience
)

type CommanderSkill struct {
	Effect   CommanderEffect `json:"effect"`
	PerLevel float64         `json:"perLevel"`
}

type CommanderRecruitment struct {
	Building BuildingID `json:"building"`
	Level    int        `json:"level"`
	Cost     Resources  `json:"cost"`
}

type CommanderRule struct {
	Skills [CommanderSkillCount]CommanderSkill `json:"skills"`
	// Recruitment is nil for the commander every player starts with.
	Recruitment *CommanderRecruitment `json:"recruitment,omitempty"`
}

// CommanderRules is keyed like CommanderCatalog; the skills are in the catalogue's order.
var CommanderRules = map[string]CommanderRule{
	"aurelius": {Skills: [CommanderSkillCount]CommanderSkill{
		{EffectAttack, 0.02}, {EffectLosses, 0.01}, {EffectCarry, 0.02}, {EffectXP, 0.05},
	}},
	"lyra": {Skills: [CommanderSkillCount]CommanderSkill{
		{EffectXP, 0.05}, {EffectLosses, 0.01}, {EffectCarry, 0.04}, {EffectAttack, 0.01},
	}, Recruitment: &CommanderRecruitment{BStable, 3, Resources{Wood: 2000, Clay: 1500, Iron: 1500}}},
	"darius": {Skills: [CommanderSkillCount]CommanderSkill{
		{EffectAttack, 0.02}, {EffectLosses, 0.01}, {EffectXP, 0.05}, {EffectLosses, 0.01},
	}, Recruitment: &CommanderRecruitment{BBarracks, 5, Resources{Wood: 1500, Clay: 2000, Iron: 1500}}},
}

// CommanderBonuses is what a commander adds to the attack they lead, as fractions.
type CommanderBonuses struct {
	Attack, Losses, Carry, XP float64
}

func CommanderBonusesOf(progress *CommanderProgress) (b CommanderBonuses) {
	if progress == nil {
		return b
	}
	for i, skill := range CommanderRules[progress.ID].Skills {
		b.add(skill.Effect, float64(max(0, min(CommanderMaxSkillLevel, progress.SkillLevels[i])))*skill.PerLevel)
	}
	for _, id := range []string{progress.Equipment.Weapon, progress.Equipment.Armor, progress.Equipment.Standard} {
		if item, ok := ItemRules[id]; ok {
			b.add(item.Effect, item.Value)
		}
	}
	return b
}

// DeputyShare is how much of a deputy's skills an army gets; a deputy's equipment does nothing.
const DeputyShare = 0.5

// ArmyBonuses is what an army's leader and deputy add together. A deputy only serves under a leader.
func ArmyBonuses(leader, deputy *CommanderProgress) CommanderBonuses {
	b := CommanderBonusesOf(leader)
	if leader == nil || deputy == nil {
		return b
	}
	for i, skill := range CommanderRules[deputy.ID].Skills {
		b.add(skill.Effect, DeputyShare*float64(max(0, min(CommanderMaxSkillLevel, deputy.SkillLevels[i])))*skill.PerLevel)
	}
	return b
}

func (b *CommanderBonuses) add(effect CommanderEffect, v float64) {
	switch effect {
	case EffectAttack:
		b.Attack += v
	case EffectLosses:
		b.Losses += v
	case EffectCarry:
		b.Carry += v
	case EffectXP:
		b.XP += v
	}
}

// RecruitCommander pays from one of the player's villages, which must have the required building.
func RecruitCommander(w World, actor PlayerID, villageID, commanderID string) error {
	v, err := ownsVillage(w, actor, villageID, "recruit-commander")
	if err != nil {
		return err
	}
	h := w.Human(actor)
	need := CommanderRules[commanderID].Recruitment
	if h == nil || need == nil {
		return Rule("invalid", nil)
	}
	if FindCommander(h, commanderID) != nil {
		return Rule("commanderOwned", nil)
	}
	Touch(w, v)
	if v.Buildings[need.Building] < need.Level {
		return Rule("commanderNeedsBuilding", map[string]any{"level": need.Level})
	}
	if !HasResources(v.Resources, need.Cost) {
		return Rule("commanderCost", nil)
	}
	SubtractResources(&v.Resources, need.Cost)
	h.Commanders = append(h.Commanders, CommanderProgress{ID: commanderID, Level: 1})
	return nil
}
