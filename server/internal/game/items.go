package game

import "slices"

// Equipment is forged once per player, kept in HumanState and worn by one commander at a time.

type ItemSlot string

const (
	SlotWeapon   ItemSlot = "weapon"
	SlotArmor    ItemSlot = "armor"
	SlotStandard ItemSlot = "standard"
)

// Combat never applies more than this from one commander, whatever their skills and equipment add up to.
const (
	MaxCommanderAttack = 0.15
	MaxCommanderLosses = 0.25
	MaxCommanderCarry  = 0.3
)

type ItemRule struct {
	Slot   ItemSlot        `json:"slot"`
	Effect CommanderEffect `json:"effect"`
	Value  float64         `json:"value"`
	Smithy int             `json:"smithy"`
	Cost   Resources       `json:"cost"`
}

// ItemOrder is the order the armory lists them in.
var ItemOrder = []string{"iron_blade", "dawn_blade", "padded_coat", "plate_harness", "pack_saddle", "supply_banner", "war_chronicle"}

var ItemRules = map[string]ItemRule{
	"iron_blade":    {SlotWeapon, EffectAttack, 0.02, 1, Resources{Wood: 800, Clay: 600, Iron: 1200}},
	"dawn_blade":    {SlotWeapon, EffectAttack, 0.04, 10, Resources{Wood: 4000, Clay: 3000, Iron: 6000}},
	"padded_coat":   {SlotArmor, EffectLosses, 0.02, 3, Resources{Wood: 900, Clay: 900, Iron: 700}},
	"plate_harness": {SlotArmor, EffectLosses, 0.04, 12, Resources{Wood: 3500, Clay: 3500, Iron: 6000}},
	"pack_saddle":   {SlotStandard, EffectCarry, 0.03, 2, Resources{Wood: 1200, Clay: 600, Iron: 600}},
	"supply_banner": {SlotStandard, EffectCarry, 0.06, 10, Resources{Wood: 6000, Clay: 3000, Iron: 3000}},
	"war_chronicle": {SlotStandard, EffectXP, 0.10, 5, Resources{Wood: 2000, Clay: 2500, Iron: 1000}},
}

// Equipment holds the item id worn in each slot, or "". A value type, so copies of a commander never share it.
type Equipment struct {
	Weapon   string `json:"weapon,omitempty"`
	Armor    string `json:"armor,omitempty"`
	Standard string `json:"standard,omitempty"`
}

func (e *Equipment) slot(s ItemSlot) *string {
	switch s {
	case SlotWeapon:
		return &e.Weapon
	case SlotArmor:
		return &e.Armor
	case SlotStandard:
		return &e.Standard
	}
	return nil
}

// ForgeItem pays from one of the player's villages, whose smithy must be high enough.
func ForgeItem(w World, actor PlayerID, villageID, itemID string) error {
	v, err := ownsVillage(w, actor, villageID, "forge-item")
	if err != nil {
		return err
	}
	h := w.Human(actor)
	rule, ok := ItemRules[itemID]
	if h == nil || !ok {
		return Rule("invalid", nil)
	}
	if slices.Contains(h.Items, itemID) {
		return Rule("itemOwned", nil)
	}
	Touch(w, v)
	if v.Buildings[BSmithy] < rule.Smithy {
		return Rule("itemNeedsSmithy", map[string]any{"level": rule.Smithy})
	}
	if !HasResources(v.Resources, rule.Cost) {
		return Rule("itemCost", nil)
	}
	SubtractResources(&v.Resources, rule.Cost)
	h.Items = append(h.Items, itemID)
	return nil
}

// EquipItem puts an owned item in a commander's slot, taking it off whoever wore it. An empty id empties the slot.
func EquipItem(h *HumanState, commanderID string, slot ItemSlot, itemID string) error {
	commander := FindCommander(h, commanderID)
	if commander == nil {
		return Rule("commanderNotOwned", nil)
	}
	target := commander.Equipment.slot(slot)
	if target == nil {
		return Rule("invalid", nil)
	}
	if itemID != "" {
		if rule, ok := ItemRules[itemID]; !ok || rule.Slot != slot || !slices.Contains(h.Items, itemID) {
			return Rule("invalid", nil)
		}
		for i := range h.Commanders {
			if worn := h.Commanders[i].Equipment.slot(slot); *worn == itemID {
				*worn = ""
			}
		}
	}
	*target = itemID
	return nil
}
