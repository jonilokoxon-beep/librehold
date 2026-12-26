package game

import (
	"math"
	"slices"
	"strconv"
	"time"
)

// Deposits are places near a village where troops can collect one resource. Every village has its own, they move
// each round and each can be emptied once. The army is on its way from the deposit the whole time it is away, so it
// counts towards the village as any returning army does, and can be met in the field.

const (
	DepositCount  = 3
	depositRadius = 7
	depositRound  = 6 * time.Hour    // at world speed 1
	gatherTime    = 30 * time.Minute // at world speed 1
	depositMin    = 5 * time.Minute  // the shortest round, however fast the world
	depositLow    = 1000
	depositHigh   = 4000
)

type Deposit struct {
	X        int      `json:"x"`
	Y        int      `json:"y"`
	Resource Resource `json:"resource"`
	Amount   float64  `json:"amount"`
	EndsAt   int64    `json:"endsAt"`
	Taken    bool     `json:"taken"`
}

func depositKey(villageID string, round int64, i int) string {
	return villageID + "/" + strconv.FormatInt(round, 10) + "/" + strconv.Itoa(i)
}

func depositClock(w World) (round, length int64) {
	length = max(int64(float64(depositRound.Milliseconds())/w.Config().WorldSpeed), depositMin.Milliseconds())
	return w.Now() / length, length
}

// DepositsOf are the deposits one of the player's villages sees now.
func DepositsOf(w World, actor PlayerID, v *Village) []Deposit {
	h := w.Human(actor)
	if h == nil {
		return nil
	}
	round, length := depositClock(w)
	size := w.Config().MapSize
	out := make([]Deposit, DepositCount)
	for i := range out {
		rng := Mulberry32(HiddenSeed(w, v.ID, "deposit", round, i))
		dx, dy := 0, 0
		for dx == 0 && dy == 0 {
			dx, dy = RandInt(rng, -depositRadius, depositRadius), RandInt(rng, -depositRadius, depositRadius)
		}
		// Mirrored at the edge, so that it stays on the map and off the village.
		if v.X+dx < 0 || v.X+dx >= size {
			dx = -dx
		}
		if v.Y+dy < 0 || v.Y+dy >= size {
			dy = -dy
		}
		out[i] = Deposit{X: v.X + dx, Y: v.Y + dy, Resource: ResourceIDs[RandInt(rng, 0, len(ResourceIDs)-1)],
			Amount: float64(RandInt(rng, depositLow/100, depositHigh/100) * 100), EndsAt: (round + 1) * length,
			Taken: slices.Contains(h.Gathered, depositKey(v.ID, round, i))}
	}
	return out
}

// Gather sends troops to a deposit. They bring home what they can carry, at most what lies there.
func Gather(w World, actor PlayerID, villageID string, index int, units UnitCounts) error {
	v, err := ownsVillage(w, actor, villageID, "gather")
	if err != nil {
		return err
	}
	h := w.Human(actor)
	if h == nil || index < 0 || index >= DepositCount {
		return Rule("invalid", nil)
	}
	Touch(w, v)
	carry := 0.0
	for _, id := range UnitIDs {
		if units[id] < 0 || units[id] > v.Units[id] {
			return Rule("gatherUnits", nil)
		}
		carry += float64(units[id]) * UnitDefs[id].Haul
	}
	if carry <= 0 {
		return Rule("gatherUnits", nil)
	}
	d := DepositsOf(w, actor, v)[index]
	if d.Taken {
		return Rule("gatherTaken", nil)
	}
	round, _ := depositClock(w)
	way := TravelTimeMs(Distance(v.X, v.Y, d.X, d.Y), SlowestSpeed(units), w.Config().UnitSpeed)
	work := int64(math.Round(float64(gatherTime.Milliseconds()) / w.Config().WorldSpeed))
	var haul Resources
	haul.Set(d.Resource, math.Floor(min(carry, d.Amount)))
	for _, id := range UnitIDs {
		v.Units[id] -= units[id]
	}
	point := FieldPoint{X: float64(d.X), Y: float64(d.Y)}
	AddCommand(w, &Command{ID: w.NewID("c"), Type: "return", Gather: true, TargetID: v.ID, Units: units, Point: &point,
		Haul: &haul, DepartedAt: w.Now(), ArrivesAt: w.Now() + max(1, 2*way+work)})
	// Only this round's keys matter; older ones are dropped.
	keep := []string{}
	for _, key := range h.Gathered {
		for i := range DepositCount {
			for _, id := range w.Player(actor).VillageIDs {
				if key == depositKey(id, round, i) {
					keep = append(keep, key)
				}
			}
		}
	}
	h.Gathered = append(keep, depositKey(v.ID, round, index))
	return nil
}
