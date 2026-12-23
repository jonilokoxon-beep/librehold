package game

// Commander progression is stored in HumanState and is authoritative on the server.
// IDs and balance values are original to Empire Dominion.
const (
	StartingCommanderID    = "aurelius"
	CommanderMaxLevel      = 60
	CommanderMaxSkillLevel = 5
	CommanderSkillCount    = 4
)

type CommanderDefinition struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Rarity      string   `json:"rarity"`
	Role        string   `json:"role"`
	Description string   `json:"description"`
	Skills      []string `json:"skills"`
}

type CommanderProgress struct {
	ID          string                   `json:"id"`
	Level       int                      `json:"level"`
	XP          int64                    `json:"xp"`
	SkillPoints int                      `json:"skillPoints"`
	SkillLevels [CommanderSkillCount]int `json:"skillLevels"`
}

var CommanderCatalog = [...]CommanderDefinition{
	{ID: "aurelius", Name: "Aurelius Vane", Title: "The Dawn Marshal", Rarity: "legendary", Role: "balanced", Description: "A measured field commander trained to lead disciplined mixed forces.", Skills: []string{"Dawn Standard", "Measured Advance", "Shielded Column", "Lasting Resolve"}},
	{ID: "lyra", Name: "Lyra Fen", Title: "Warden of the Greenways", Rarity: "epic", Role: "cavalry", Description: "A mobile commander known for scouting routes and protecting supply lines.", Skills: []string{"Wayfinder", "Swift Current", "Living Supply", "River Ambush"}},
	{ID: "darius", Name: "Darius Korr", Title: "The Iron Bastion", Rarity: "epic", Role: "infantry", Description: "A fortress captain whose doctrine emphasizes formation discipline and endurance.", Skills: []string{"Iron Formation", "Hold the Line", "Forge Discipline", "Unbroken Wall"}},
}

func CommanderByID(id string) (CommanderDefinition, bool) {
	for _, def := range CommanderCatalog {
		if def.ID == id {
			return def, true
		}
	}
	return CommanderDefinition{}, false
}

func StartingCommanders() []CommanderProgress {
	return []CommanderProgress{{ID: StartingCommanderID, Level: 1}}
}

func CommanderXPForNextLevel(level int) int64 {
	if level < 1 {
		level = 1
	}
	if level >= CommanderMaxLevel {
		return 0
	}
	return int64(level) * 100
}

func FindCommander(h *HumanState, id string) *CommanderProgress {
	if h == nil {
		return nil
	}
	for i := range h.Commanders {
		if h.Commanders[i].ID == id {
			return &h.Commanders[i]
		}
	}
	return nil
}

// SetActiveCommander only accepts a commander already owned by the player.
func SetActiveCommander(h *HumanState, id string) error {
	if _, ok := CommanderByID(id); !ok {
		return Rule("unknownCommander", map[string]any{"id": id})
	}
	if FindCommander(h, id) == nil {
		return Rule("commanderNotOwned", map[string]any{"id": id})
	}
	h.ActiveCommanderID = id
	return nil
}

// AwardCommanderXP is called by authoritative game events, never by client-submitted values.
func AwardCommanderXP(h *HumanState, id string, amount int64) (int, error) {
	if amount < 0 {
		return 0, Rule("invalidCommanderXP", nil)
	}
	commander := FindCommander(h, id)
	if commander == nil {
		return 0, Rule("commanderNotOwned", map[string]any{"id": id})
	}
	if commander.Level < 1 {
		commander.Level = 1
	}
	if commander.Level > CommanderMaxLevel {
		commander.Level = CommanderMaxLevel
	}
	if commander.Level == CommanderMaxLevel || amount == 0 {
		return 0, nil
	}
	commander.XP += amount
	gained := 0
	for commander.Level < CommanderMaxLevel {
		needed := CommanderXPForNextLevel(commander.Level)
		if commander.XP < needed {
			break
		}
		commander.XP -= needed
		commander.Level++
		commander.SkillPoints++
		gained++
	}
	if commander.Level == CommanderMaxLevel {
		commander.XP = 0
	}
	return gained, nil
}

// UpgradeCommanderSkill spends one earned skill point and enforces the four-skill cap.
func UpgradeCommanderSkill(h *HumanState, id string, skillIndex int) error {
	commander := FindCommander(h, id)
	if commander == nil {
		return Rule("commanderNotOwned", map[string]any{"id": id})
	}
	if _, ok := CommanderByID(id); !ok {
		return Rule("unknownCommander", map[string]any{"id": id})
	}
	if skillIndex < 0 || skillIndex >= CommanderSkillCount {
		return Rule("unknownCommanderSkill", nil)
	}
	if commander.SkillPoints < 1 {
		return Rule("noCommanderSkillPoints", nil)
	}
	if commander.SkillLevels[skillIndex] >= CommanderMaxSkillLevel {
		return Rule("commanderSkillMaxed", nil)
	}
	commander.SkillLevels[skillIndex]++
	commander.SkillPoints--
	return nil
}

// CommanderBattleBonuses returns the two currently implemented village-battle doctrines.
// Skill 1 adds up to 10% attack (2% per level); skill 2 reduces victorious
// attack-march losses by up to 5% (1% per level). Other skills remain progression-only.
func CommanderBattleBonuses(progress *CommanderProgress) (attackBonus, lossReduction float64) {
	if progress == nil {
		return 0, 0
	}
	attackLevels := max(0, min(CommanderMaxSkillLevel, progress.SkillLevels[0]))
	lossLevels := max(0, min(CommanderMaxSkillLevel, progress.SkillLevels[1]))
	return float64(attackLevels) * 0.02, float64(lossLevels) * 0.01
}
